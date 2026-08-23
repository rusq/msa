package ups

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestUPSDeviceString(t *testing.T) {
	device := UPSDevice{Name: "ups1", Host: "server"}

	if got, want := device.String(), "ups1@server"; got != want {
		t.Errorf("UPSDevice.String() = %q; want %q", got, want)
	}
}

func TestUPSServiceDevices(t *testing.T) {
	tests := []struct {
		name        string
		host        string
		output      string
		wantArgs    string
		wantDevices []UPSDevice
	}{
		{
			name:        "defaults to localhost",
			output:      "ups1\n",
			wantArgs:    "-l\nlocalhost\n",
			wantDevices: []UPSDevice{{Name: "ups1", Host: "localhost"}},
		},
		{
			name:     "uses remote host and skips blank lines",
			host:     "server",
			output:   "ups1\n\nups2\n",
			wantArgs: "-l\nserver\n",
			wantDevices: []UPSDevice{
				{Name: "ups1", Host: "server"},
				{Name: "ups2", Host: "server"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			argsFile := installFakeUPSC(t)
			t.Setenv("TEST_UPSC_LIST_OUTPUT", tt.output)

			var svc UPSService
			got, err := svc.Devices(context.Background(), tt.host)
			if err != nil {
				t.Fatalf("UPSService.Devices() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.wantDevices) {
				t.Errorf("UPSService.Devices() = %#v; want %#v", got, tt.wantDevices)
			}
			assertFileContents(t, argsFile, tt.wantArgs)
		})
	}

	t.Run("returns command error", func(t *testing.T) {
		installFakeUPSC(t)
		t.Setenv("TEST_UPSC_FAIL_ON", "list")

		var svc UPSService
		_, err := svc.Devices(context.Background(), "server")
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("UPSService.Devices() error = %v; want *exec.ExitError", err)
		}
	})
}

func TestDetermineDeviceExplicitDevice(t *testing.T) {
	tests := []struct {
		name string
		host string
		args []string
		want string
	}{
		{
			name: "applies remote host to bare device",
			host: "remote",
			args: []string{"ups1"},
			want: "ups1@remote",
		},
		{
			name: "preserves qualified device",
			host: "remote",
			args: []string{"ups1@other-host"},
			want: "ups1@other-host",
		},
		{
			name: "preserves bare device without host",
			args: []string{"ups1"},
			want: "ups1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := determineDevice(context.Background(), tt.host, tt.args)
			if err != nil {
				t.Fatalf("determineDevice() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("determineDevice() = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestDetermineDeviceDiscoveredDevice(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		output  string
		failOn  string
		want    string
		wantErr string
	}{
		{
			name:   "uses only localhost device",
			output: "ups1\n",
			want:   "ups1@localhost",
		},
		{
			name:   "uses only remote device",
			host:   "server",
			output: "ups1\n",
			want:   "ups1@server",
		},
		{
			name:    "rejects no devices",
			wantErr: `no devices detected on host: "localhost"`,
		},
		{
			name:    "rejects multiple devices",
			output:  "ups1\nups2\n",
			wantErr: "multiple devices detected (num=2)",
		},
		{
			name:   "returns discovery error",
			failOn: "list",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			installFakeUPSC(t)
			t.Setenv("TEST_UPSC_LIST_OUTPUT", tt.output)
			t.Setenv("TEST_UPSC_FAIL_ON", tt.failOn)

			got, err := determineDevice(context.Background(), tt.host, nil)
			if tt.failOn != "" {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("determineDevice() error = %v; want *exec.ExitError", err)
				}
				return
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("determineDevice() error = %v; want error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("determineDevice() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("determineDevice() = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestRunList(t *testing.T) {
	argsFile := installFakeUPSC(t)
	t.Setenv("TEST_UPSC_LIST_OUTPUT", "ups1\nups2\n")

	stdout, _, err := captureOutput(t, func() error {
		return runList(context.Background(), cmdList, []string{"server"})
	})
	if err != nil {
		t.Fatalf("runList() error = %v", err)
	}
	if want := "ups1@server\nups2@server\n"; stdout != want {
		t.Errorf("runList() stdout = %q; want %q", stdout, want)
	}
	assertFileContents(t, argsFile, "-l\nserver\n")
}

func TestRunStatus(t *testing.T) {
	t.Run("runs status for resolved device", func(t *testing.T) {
		argsFile := installFakeUPSC(t)
		t.Setenv("TEST_UPSC_STATUS_OUTPUT", "battery.charge: 100\n")
		setStatusHost(t, "server")

		stdout, _, err := captureOutput(t, func() error {
			return runStatus(context.Background(), cmdStatus, []string{"ups1"})
		})
		if err != nil {
			t.Fatalf("runStatus() error = %v", err)
		}
		if want := "battery.charge: 100\n"; stdout != want {
			t.Errorf("runStatus() stdout = %q; want %q", stdout, want)
		}
		assertFileContents(t, argsFile, "ups1@server\n")
	})

	t.Run("returns status command error and forwards stderr", func(t *testing.T) {
		installFakeUPSC(t)
		t.Setenv("TEST_UPSC_FAIL_ON", "status")
		setStatusHost(t, "")

		_, stderr, err := captureOutput(t, func() error {
			return runStatus(context.Background(), cmdStatus, []string{"ups1"})
		})
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("runStatus() error = %v; want *exec.ExitError", err)
		}
		if want := "fake upsc failure\n"; stderr != want {
			t.Errorf("runStatus() stderr = %q; want %q", stderr, want)
		}
	})
}

func installFakeUPSC(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args.txt")
	script := `#!/bin/sh
printf '%s\n' "$@" >> "$TEST_UPSC_ARGS_FILE"
if [ "$1" = "-l" ]; then
  if [ "$TEST_UPSC_FAIL_ON" = "list" ]; then
    printf 'fake upsc failure\n' >&2
    exit 7
  fi
  printf '%s' "$TEST_UPSC_LIST_OUTPUT"
  exit 0
fi
if [ "$TEST_UPSC_FAIL_ON" = "status" ]; then
  printf 'fake upsc failure\n' >&2
  exit 7
fi
printf '%s' "$TEST_UPSC_STATUS_OUTPUT"
`
	path := filepath.Join(dir, "upsc")
	if err := os.WriteFile(path, []byte(script), 0700); err != nil {
		t.Fatalf("write fake upsc: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TEST_UPSC_ARGS_FILE", argsFile)
	return argsFile
}

func setStatusHost(t *testing.T, host string) {
	t.Helper()
	original := *statusHost
	*statusHost = host
	t.Cleanup(func() { *statusHost = original })
}

func captureOutput(t *testing.T, fn func() error) (string, string, error) {
	t.Helper()
	stdout, err := os.CreateTemp(t.TempDir(), "stdout-*.txt")
	if err != nil {
		t.Fatalf("create stdout capture: %v", err)
	}
	stderr, err := os.CreateTemp(t.TempDir(), "stderr-*.txt")
	if err != nil {
		t.Fatalf("create stderr capture: %v", err)
	}

	originalStdout, originalStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdout, stderr
	t.Cleanup(func() {
		os.Stdout, os.Stderr = originalStdout, originalStderr
	})
	runErr := fn()
	os.Stdout, os.Stderr = originalStdout, originalStderr

	if err := stdout.Close(); err != nil {
		t.Fatalf("close stdout capture: %v", err)
	}
	if err := stderr.Close(); err != nil {
		t.Fatalf("close stderr capture: %v", err)
	}
	stdoutBytes, err := os.ReadFile(stdout.Name())
	if err != nil {
		t.Fatalf("read stdout capture: %v", err)
	}
	stderrBytes, err := os.ReadFile(stderr.Name())
	if err != nil {
		t.Fatalf("read stderr capture: %v", err)
	}
	return string(stdoutBytes), string(stderrBytes), runErr
}

func assertFileContents(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %q: %v", path, err)
	}
	if string(got) != want {
		t.Errorf("%s = %q; want %q", path, got, want)
	}
}
