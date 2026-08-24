package cmdssh

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidHost(t *testing.T) {
	tests := []struct {
		name string
		host string
		want bool
	}{
		{name: "single label", host: "jumpbox", want: true},
		{name: "localhost", host: "localhost", want: true},
		{name: "fully qualified", host: "jump.example.com", want: true},
		{name: "trailing dot", host: "jump.example.com.", want: true},
		{name: "IPv4", host: "192.168.1.10", want: true},
		{name: "IPv6", host: "2001:db8::10", want: true},
		{name: "empty", host: "", want: false},
		{name: "leading hyphen", host: "-jumpbox", want: false},
		{name: "trailing hyphen", host: "jumpbox-", want: false},
		{name: "whitespace", host: "jump box", want: false},
		{name: "empty label", host: "jump..example", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validHost(tt.host); got != tt.want {
				t.Errorf("validHost(%q) = %v; want %v", tt.host, got, tt.want)
			}
		})
	}
}

func TestReverseSSHExitOnForwardFailureOption(t *testing.T) {
	stubLocalSSHPortDial(t, nil)
	dir := t.TempDir()
	recordFile := filepath.Join(dir, "args.txt")
	writeSSHScript(t, dir, `printf '%s\n' "$@" > "$TEST_RECORD_FILE"
read command
exit 0`)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TEST_RECORD_FILE", recordFile)

	if err := reverseSSHWithInput(context.Background(), "jumpbox", "22", "2222", strings.NewReader("\n")); err != nil {
		t.Fatalf("reverseSSHWithInput() error = %v", err)
	}

	got, err := os.ReadFile(recordFile)
	if err != nil {
		t.Fatalf("read recorded arguments: %v", err)
	}
	want := "-o\nExitOnForwardFailure=yes\n-R\n2222:localhost:22\njumpbox\n"
	if string(got) != want {
		t.Errorf("ssh arguments = %q; want %q", got, want)
	}
}

func TestReverseSSHReturnsProcessFailureWithoutInput(t *testing.T) {
	stubLocalSSHPortDial(t, nil)
	dir := t.TempDir()
	writeSSHScript(t, dir, "exit 17")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	reader, writer := io.Pipe()
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })

	err := reverseSSHWithInput(context.Background(), "jumpbox", "22", "2222", reader)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("reverseSSHWithInput() error = %v; want *exec.ExitError", err)
	}
}

func TestReverseSSHStopsWhenContextIsCanceled(t *testing.T) {
	stubLocalSSHPortDial(t, nil)
	dir := t.TempDir()
	readyFile := filepath.Join(dir, "ready")
	writeSSHScript(t, dir, "touch \"$TEST_READY_FILE\"\nwhile :; do read command; done")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TEST_READY_FILE", readyFile)

	reader, writer := io.Pipe()
	t.Cleanup(func() { _ = reader.Close(); _ = writer.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := make(chan error, 1)
	go func() {
		result <- reverseSSHWithInput(ctx, "jumpbox", "22", "2222", reader)
	}()
	waitForFile(t, readyFile)
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("reverseSSHWithInput() error = %v; want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reverseSSHWithInput() did not stop after context cancellation")
	}
}

func TestReverseSSHRejectsUnavailableLocalPort(t *testing.T) {
	stubLocalSSHPortDial(t, errors.New("connection refused"))
	dir := t.TempDir()
	marker := filepath.Join(dir, "started")
	writeSSHScript(t, dir, "touch \"$TEST_STARTED_FILE\"")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TEST_STARTED_FILE", marker)

	err := reverseSSHWithInput(context.Background(), "jumpbox", "22", "2222", strings.NewReader("\n"))
	if err == nil || !strings.Contains(err.Error(), "not accepting connections") {
		t.Fatalf("reverseSSHWithInput() error = %v; want unavailable local port error", err)
	}
	if _, statErr := os.Stat(marker); !os.IsNotExist(statErr) {
		t.Fatalf("ssh process started despite unavailable local port: stat error = %v", statErr)
	}
}

func TestCheckLocalSSHPort(t *testing.T) {
	stubLocalSSHPortDial(t, nil)
	if err := checkLocalSSHPort(context.Background(), "22"); err != nil {
		t.Fatalf("checkLocalSSHPort(%q) error = %v", "22", err)
	}

	stubLocalSSHPortDial(t, errors.New("connection refused"))
	if err := checkLocalSSHPort(context.Background(), "22"); err == nil {
		t.Fatal("checkLocalSSHPort() succeeded for unavailable port")
	}
}

func writeSSHScript(t *testing.T, dir, body string) {
	t.Helper()
	path := filepath.Join(dir, "ssh")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
		t.Fatalf("write fake ssh: %v", err)
	}
}

func stubLocalSSHPortDial(t *testing.T, dialErr error) {
	t.Helper()
	previous := dialLocalSSHPort
	dialLocalSSHPort = func(context.Context, string, string) (net.Conn, error) {
		if dialErr != nil {
			return nil, dialErr
		}
		client, server := net.Pipe()
		_ = server.Close()
		return client, nil
	}
	t.Cleanup(func() { dialLocalSSHPort = previous })
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q", path)
}
