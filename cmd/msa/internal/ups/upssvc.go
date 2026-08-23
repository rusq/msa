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

func (s *UPSService) Devices(ctx context.Context, host string) ([]UPSDevice, error) {
	if host == "" {
		host = "localhost"
	}
	command := exec.CommandContext(ctx, "upsc", "-l", host)
	var buf bytes.Buffer
	var errbuf bytes.Buffer
	command.Stdout = &buf
	command.Stderr = &errbuf
	if err := command.Run(); err != nil {
		os.Stderr.Write(errbuf.Bytes())
		return nil, err
	}
	var devices []UPSDevice
	lines := bytes.SplitSeq(buf.Bytes(), []byte{'\n'})
	for line := range lines {
		if len(line) == 0 {
			continue
		}
		devices = append(devices, UPSDevice{Name: string(line), Host: host})
	}
	return devices, nil
}
