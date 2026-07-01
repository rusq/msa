package runtime

import (
	"context"
	"os"
	"os/exec"
)

type SudoOpt func(s *SudoEnv)

func Sudo(enabled bool, opts ...SudoOpt) SudoEnv {
	s := SudoEnv{
		Enabled: enabled,
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

type SudoEnv struct {
	Login   bool
	Enabled bool
}

// Run is a wrapper for cmd.Run. If needSudo is set, it will attempt to run the command under sudo
func (s SudoEnv) Run(ctx context.Context, name string, arg ...string) error {
	if s.Enabled {
		arg = prepend(name, arg)
		name = "sudo"
		if s.Login {
			arg = prepend("--login", arg)
		}
	}
	return run(ctx, name, arg...)
}

// Output is a wrapper for cmd.Output. If needSudo is set, it will attempt to run the command under sudo.
func (s SudoEnv) Output(ctx context.Context, name string, arg ...string) ([]byte, error) {
	if s.Enabled {
		arg = prepend(name, arg)
		name = "sudo"
		if s.Login {
			arg = prepend("--login", arg)
		}
	}
	return output(ctx, name, arg...)
}

func prepend[E any, S ~[]E](s E, ss S) S {
	return append(S{s}, ss...)
}

func Run(ctx context.Context, name string, arg ...string) error {
	return run(ctx, name, arg...)
}

func Output(ctx context.Context, name string, arg ...string) ([]byte, error) {
	return output(ctx, name, arg...)
}

func run(ctx context.Context, name string, arg ...string) error {
	cmd := exec.CommandContext(ctx, name, arg...)

	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func output(ctx context.Context, name string, arg ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, arg...)

	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	return cmd.Output()
}
