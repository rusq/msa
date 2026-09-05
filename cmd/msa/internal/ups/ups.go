package ups

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/rusq/msa/cmd/msa/internal/golang/base"
)

var CmdUPS = &base.Command{
	UsageLine:   "ups [flags] [command]",
	Short:       "shows ups status",
	Long:        "",
	Flag:        flag.FlagSet{},
	CustomFlags: false,
	FlagMask:    0,
	PrintFlags:  false,
	Commands:    []*base.Command{cmdList, cmdStatus, cmdRestart},
}

var cmdList = &base.Command{
	UsageLine:   "list",
	Short:       "lists all UPS devices (localhost default)",
	Long:        "",
	Flag:        flag.FlagSet{},
	CustomFlags: false,
	FlagMask:    0,
	PrintFlags:  false,
	Run:         runList,
}

func runList(ctx context.Context, cmd *base.Command, args []string) error {

	var host string
	if len(args) > 0 {
		host = args[0]
	}

	var svc UPSService
	devices, err := svc.Devices(ctx, host)
	if err != nil {
		return err
	}
	for _, device := range devices {
		os.Stdout.WriteString(device.String() + "\n")
	}

	return nil
}

var cmdStatus = &base.Command{
	UsageLine:  "status",
	Short:      "shows the status of a UPS device",
	Long:       "",
	PrintFlags: true,
}

func determineDevice(ctx context.Context, host string, args []string) (string, error) {
	if len(args) > 0 {
		device := args[0]
		if host != "" && !strings.Contains(device, "@") {
			device += "@" + host
		}
		return device, nil
	}
	if host == "" {
		host = "localhost"
	}

	var svc UPSService
	devs, err := svc.Devices(ctx, host)
	if err != nil {
		return "", err
	}
	if len(devs) == 0 {
		return "", fmt.Errorf("no devices detected on host: %q", host)
	}
	if len(devs) > 1 {
		return "", fmt.Errorf("multiple devices detected (num=%d), you need to specify the device name", len(devs))
	}
	return devs[0].String(), nil
}

var (
	statusHost = cmdStatus.Flag.String("h", "", "`hostname` (default: localhost)")
)

func init() {
	cmdStatus.Run = runStatus
}

func runStatus(ctx context.Context, cmd *base.Command, args []string) error {
	device, err := determineDevice(ctx, *statusHost, args)
	if err != nil {
		return err
	}

	command := exec.CommandContext(ctx, "upsc", device)
	command.Stdout = os.Stdout
	var errbuf bytes.Buffer
	command.Stderr = &errbuf
	if err := command.Run(); err != nil {
		os.Stderr.Write(errbuf.Bytes())
		return err
	}
	return nil
}

var cmdRestart = &base.Command{
	UsageLine:  "restart",
	Short:      "restarts a UPS driver",
	Long:       "",
	PrintFlags: true,
	Run:        runRestart,
}

func runRestart(ctx context.Context, cmd *base.Command, args []string) error {
	// sudo upsdrvctl start
	command := exec.CommandContext(ctx, "upsdrvctl", "start") // let the user run sudo if needed
	command.Stdout = os.Stdout
	var errbuf bytes.Buffer
	command.Stderr = &errbuf
	if err := command.Run(); err != nil {
		os.Stderr.Write(errbuf.Bytes())
		return err
	}
	return nil
}
