package cmdssh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"regexp"
	"runtime/trace"
	"strings"
	"time"

	"github.com/rusq/msa/cmd/msa/internal/cfg"
	"github.com/rusq/msa/cmd/msa/internal/golang/base"
	"github.com/rusq/osenv/v2"
)

var cmdReverseSSH = &base.Command{
	UsageLine:  "msa ssh reverse [flags]",
	PrintFlags: true,
	Commands:   []*base.Command{},
}

var (
	localPort   = cmdReverseSSH.Flag.String("P", osenv.Value("LOCAL_SSH_PORT", "22"), "local SSH port that SSH daemon is listening on this machine")
	jumpboxPort = cmdReverseSSH.Flag.String("R", osenv.Value("JUMPBOX_SSH_PORT", "2222"), "jumpbox port (a port on a remote machine that will act as a reverse ssh port for this machine)")
)

func init() {
	cmdReverseSSH.Run = runReverseSSH
}

func runReverseSSH(ctx context.Context, cmd *base.Command, args []string) error {
	var jumphost string
	if len(args) == 0 {
		var ok bool
		jumphost, ok = cfg.Get("jumphost")
		if !ok {
			return errors.New("jump host is not provided, nor it exists in the stored configuration")
		}
	} else {
		jumphost = args[0]
	}

	return reverseSSH(ctx, jumphost, *localPort, *jumpboxPort)
}

var validPortRE = regexp.MustCompile("^[a-z0-9]+$")

const localPortCheckTimeout = time.Second

var dialLocalSSHPort = func(ctx context.Context, network, address string) (net.Conn, error) {
	dialer := net.Dialer{Timeout: localPortCheckTimeout}
	return dialer.DialContext(ctx, network, address)
}

func reverseSSH(ctx context.Context, jumphost, localPort, jumpboxPort string) error {
	return reverseSSHWithInput(ctx, jumphost, localPort, jumpboxPort, os.Stdin)
}

func reverseSSHWithInput(ctx context.Context, jumphost, localPort, jumpboxPort string, stdin io.Reader) error {
	ctx, task := trace.NewTask(ctx, "revssh")
	defer task.End()

	for what, val := range map[string]string{
		"local":   localPort,
		"jumpbox": jumpboxPort,
	} {
		if !validPortRE.MatchString(val) {
			return fmt.Errorf("illegal %s port value: %q", what, val)
		}
	}
	if !validHost(jumphost) {
		return fmt.Errorf("illegal hostname: %q", jumphost)
	}
	if err := checkLocalSSHPort(ctx, localPort); err != nil {
		return err
	}

	forwardExpr := fmt.Sprintf("%s:%s:%s", jumpboxPort, "localhost", localPort)

	cmd := exec.CommandContext(ctx, "ssh", "-o", "ExitOnForwardFailure=yes", "-R", forwardExpr, jumphost)
	var outbuf bytes.Buffer
	cmd.Stdout = &outbuf
	var errbuf bytes.Buffer
	cmd.Stderr = &errbuf

	jw, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("unable to connect to command's STDIN: %w", err)
	}
	if err := cmd.Start(); err != nil {
		dumperrbuf(&errbuf)
		return fmt.Errorf("failed to start the process: %w", err)
	}
	slog.InfoContext(ctx, "ssh command started", "PID", cmd.Process.Pid)
	slog.InfoContext(ctx, "SSH forwarding started, press enter to terminate.", "jumpbox", jumphost)
	slog.InfoContext(ctx, "To connect to this host from the jumpbox use the following command on jumpbox:")
	slog.InfoContext(ctx, fmt.Sprintf("ssh -p %s <your_user>@localhost", jumpboxPort))

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
	}()

	inputCh := make(chan struct{}, 1)
	go func() {
		_, _ = fmt.Fscanln(stdin)
		inputCh <- struct{}{}
	}()

	select {
	case err := <-waitCh:
		dumperrbuf(&errbuf)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			return fmt.Errorf("command did not terminate successfully: %w", err)
		}
	case <-ctx.Done():
		<-waitCh
		dumperrbuf(&errbuf)
		return ctx.Err()
	case <-inputCh:
		slog.InfoContext(ctx, "sending exit command")
		if _, err := fmt.Fprintln(jw, "exit"); err != nil {
			dumperrbuf(&errbuf)
			<-waitCh
			return fmt.Errorf("error sending exit to the remote host: %w", err)
		}
		if err := <-waitCh; err != nil {
			dumperrbuf(&errbuf)
			return fmt.Errorf("command did not terminate successfully: %w", err)
		}
	}
	slog.InfoContext(ctx, "forwarding stopped, all ok")

	return nil
}

func checkLocalSSHPort(ctx context.Context, port string) error {
	conn, err := dialLocalSSHPort(ctx, "tcp", net.JoinHostPort("localhost", port))
	if err != nil {
		return fmt.Errorf("local SSH port %q is not accepting connections: %w", port, err)
	}
	if err := conn.Close(); err != nil {
		return fmt.Errorf("close local SSH port check connection: %w", err)
	}
	return nil
}

func validHost(host string) bool {
	if host == "" || strings.TrimSpace(host) != host {
		return false
	}
	if net.ParseIP(host) != nil {
		return true
	}

	host = strings.TrimSuffix(host, ".")
	if host == "" || len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

func dumperrbuf(eb *bytes.Buffer) {
	if eb.Len() > 0 {
		os.Stderr.Write(eb.Bytes())
	}
}
