package ups

import (
	"bytes"
	"context"
	"os"
	"os/exec"
)

type UPSService struct{}

type UPSDevice struct {
	Name string
	Host string
}

func (d *UPSDevice) String() string {
	return d.Name + "@" + d.Host
}

func (s *UPSService) ListDevices(ctx context.Context, host string) ([]UPSDevice, error) {
	if host == "" {
		host = "localhost"
	}
	command := exec.CommandContext(ctx, "upsc", "-l", host)
	var buf bytes.Buffer
	command.Stdout = &buf
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return nil, err
	}
	var devices []UPSDevice
	lines := bytes.Split(buf.Bytes(), []byte{'\n'})
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		devices = append(devices, UPSDevice{Name: string(line), Host: host})
	}
	return devices, nil
}
