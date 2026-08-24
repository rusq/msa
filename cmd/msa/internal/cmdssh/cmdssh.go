package cmdssh

import (
	"github.com/rusq/msa/cmd/msa/internal/golang/base"
)

var CmdSSH = &base.Command{
	UsageLine:  "msa ssh [subcommand] [flags]",
	Short:      "SSH utility",
	PrintFlags: true,
	Commands: []*base.Command{
		cmdReverseSSH,
	},
}
