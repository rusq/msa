package lix

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"

	"github.com/rusq/msa/cmd/msa/internal/cfg"
	"github.com/rusq/msa/cmd/msa/internal/golang/base"
	"github.com/rusq/msa/cmd/msa/internal/runenv"
)

var CmdLIX = &base.Command{
	UsageLine:  "msa lix [subcommand]",
	Short:      "Login Items & eXtension",
	PrintFlags: false,
	Long: `
Operates on General -> Login Items & Extensions
`,
	Commands: []*base.Command{
		cmdLS,
	},
}

var cmdLS = &base.Command{
	UsageLine:   "msa lix ls [filter ...]",
	Short:       "list background items",
	CustomFlags: false,
	FlagMask:    0,
	PrintFlags:  true,
	Run:         runLS,
}

func runLS(ctx context.Context, cmd *base.Command, args []string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("unsupported on this OS")
	}
	s := runenv.Sudo(cfg.NeedSudo)
	if len(args) == 0 {
		return s.Run(ctx, "sfltool", "dumpbtm")
	}
	out, err := s.Output(ctx, "sfltool", "dumpbtm")
	if err != nil {
		return err
	}
	filtered, err := filterRecords(out, args)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(filtered)
	return err
}

func filterRecords(input []byte, filters []string) ([]byte, error) {
	if len(filters) == 0 {
		return input, nil
	}
	patterns, err := compileFilters(filters)
	if err != nil {
		return nil, err
	}

	records := splitRecords(string(input))
	var matches []string
	for _, record := range records {
		if record == "" {
			continue
		}
		for _, pattern := range patterns {
			if pattern.MatchString(record) {
				matches = append(matches, record)
				break
			}
		}
	}
	if len(matches) == 0 {
		return nil, nil
	}
	return []byte(strings.Join(matches, "\n\n") + "\n"), nil
}

func compileFilters(filters []string) ([]*regexp.Regexp, error) {
	patterns := make([]*regexp.Regexp, 0, len(filters))
	for _, filter := range filters {
		pattern, err := regexp.Compile(filter)
		if err != nil {
			return nil, fmt.Errorf("invalid filter %q: %w", filter, err)
		}
		patterns = append(patterns, pattern)
	}
	return patterns, nil
}

func splitRecords(input string) []string {
	input = strings.Trim(input, "\n")
	if input == "" {
		return nil
	}
	return regexp.MustCompile(`\n[ \t]*\n`).Split(input, -1)
}
