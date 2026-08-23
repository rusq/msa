package ups

import (
	"context"
	"flag"
	"os"
	"os/exec"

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
	Commands:    []*base.Command{cmdList, cmdStatus},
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
	devices, err := svc.ListDevices(ctx, host)
	if err != nil {
		return err
	}
	for _, device := range devices {
		os.Stdout.WriteString(device.String() + "\n")
	}

	return nil
}

var cmdStatus = &base.Command{
	UsageLine:   "status",
	Short:       "shows the status of a UPS device",
	Long:        "",
	Flag:        flag.FlagSet{},
	CustomFlags: false,
	FlagMask:    0,
	PrintFlags:  false,
	Run:         runStatus,
}

func runStatus(ctx context.Context, cmd *base.Command, args []string) error {
	command := exec.CommandContext(ctx, "upsc", "apc@localhost")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return err
	}
	return nil
}
