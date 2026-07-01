package runtime

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSudo(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		got := Sudo(false)
		want := SudoEnv{Enabled: false}
		if got != want {
			t.Errorf("Sudo(false) = %+v; want %+v", got, want)
		}
	})

	t.Run("enabled with option", func(t *testing.T) {
		got := Sudo(true, func(s *SudoEnv) {
			s.Login = true
		})
		want := SudoEnv{Enabled: true, Login: true}
		if got != want {
			t.Errorf("Sudo(true, opt) = %+v; want %+v", got, want)
		}
	})
}

func TestSudoEnvRun(t *testing.T) {
	ctx := context.Background()

	t.Run("disabled runs command directly", func(t *testing.T) {
		dir := t.TempDir()
		recordFile := filepath.Join(dir, "args.txt")
		writeScript(t, dir, "tool", `printf '%s\n' "$@" > "$TEST_RECORD_FILE"`)
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		t.Setenv("TEST_RECORD_FILE", recordFile)

		if err := Sudo(false).Run(ctx, "tool", "alpha", "beta"); err != nil {
			t.Fatalf("Sudo(false).Run() error = %v", err)
		}
		assertFile(t, recordFile, "alpha\nbeta\n")
	})

	t.Run("enabled runs through sudo", func(t *testing.T) {
		dir := t.TempDir()
		recordFile := filepath.Join(dir, "args.txt")
		writeScript(t, dir, "sudo", `printf '%s\n' "$@" > "$TEST_RECORD_FILE"`)
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		t.Setenv("TEST_RECORD_FILE", recordFile)

		if err := Sudo(true).Run(ctx, "tool", "alpha", "beta"); err != nil {
			t.Fatalf("Sudo(true).Run() error = %v", err)
		}
		assertFile(t, recordFile, "tool\nalpha\nbeta\n")
	})

	t.Run("login adds sudo login flag", func(t *testing.T) {
		dir := t.TempDir()
		recordFile := filepath.Join(dir, "args.txt")
		writeScript(t, dir, "sudo", `printf '%s\n' "$@" > "$TEST_RECORD_FILE"`)
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		t.Setenv("TEST_RECORD_FILE", recordFile)

		if err := (SudoEnv{Enabled: true, Login: true}).Run(ctx, "tool", "alpha"); err != nil {
			t.Fatalf("SudoEnv{Enabled: true, Login: true}.Run() error = %v", err)
		}
		assertFile(t, recordFile, "--login\ntool\nalpha\n")
	})
}

func TestSudoEnvOutput(t *testing.T) {
	ctx := context.Background()

	t.Run("disabled captures command stdout", func(t *testing.T) {
		dir := t.TempDir()
		writeScript(t, dir, "tool", `printf '%s\n' "$@"`)
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

		got, err := Sudo(false).Output(ctx, "tool", "alpha", "beta")
		if err != nil {
			t.Fatalf("Sudo(false).Output() error = %v", err)
		}
		if string(got) != "alpha\nbeta\n" {
			t.Errorf("Sudo(false).Output() = %q; want %q", got, "alpha\nbeta\n")
		}
	})

	t.Run("enabled captures sudo stdout", func(t *testing.T) {
		dir := t.TempDir()
		writeScript(t, dir, "sudo", `printf '%s\n' "$@"`)
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

		got, err := Sudo(true).Output(ctx, "tool", "alpha", "beta")
		if err != nil {
			t.Fatalf("Sudo(true).Output() error = %v", err)
		}
		if string(got) != "tool\nalpha\nbeta\n" {
			t.Errorf("Sudo(true).Output() = %q; want %q", got, "tool\nalpha\nbeta\n")
		}
	})

	t.Run("login adds sudo login flag", func(t *testing.T) {
		dir := t.TempDir()
		writeScript(t, dir, "sudo", `printf '%s\n' "$@"`)
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

		got, err := (SudoEnv{Enabled: true, Login: true}).Output(ctx, "tool", "alpha")
		if err != nil {
			t.Fatalf("SudoEnv{Enabled: true, Login: true}.Output() error = %v", err)
		}
		if string(got) != "--login\ntool\nalpha\n" {
			t.Errorf("SudoEnv{Enabled: true, Login: true}.Output() = %q; want %q", got, "--login\ntool\nalpha\n")
		}
	})
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	recordFile := filepath.Join(dir, "args.txt")
	writeScript(t, dir, "tool", `printf '%s\n' "$@" > "$TEST_RECORD_FILE"`)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TEST_RECORD_FILE", recordFile)

	if err := Run(context.Background(), "tool", "alpha", "beta"); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	assertFile(t, recordFile, "alpha\nbeta\n")
}

func TestOutput(t *testing.T) {
	t.Run("captures stdout", func(t *testing.T) {
		dir := t.TempDir()
		writeScript(t, dir, "tool", `printf '%s\n' "$@"`)
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

		got, err := Output(context.Background(), "tool", "alpha", "beta")
		if err != nil {
			t.Fatalf("Output() error = %v", err)
		}
		if string(got) != "alpha\nbeta\n" {
			t.Errorf("Output() = %q; want %q", got, "alpha\nbeta\n")
		}
	})

	t.Run("returns exit error", func(t *testing.T) {
		dir := t.TempDir()
		writeScript(t, dir, "tool", `exit 7`)
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

		_, err := Output(context.Background(), "tool")
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("Output() error = %v; want *exec.ExitError", err)
		}
	})
}

func TestPrepend(t *testing.T) {
	got := prepend("first", []string{"second", "third"})
	want := []string{"first", "second", "third"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("prepend() = %#v; want %#v", got, want)
	}
}

func writeScript(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	content := "#!/bin/sh\n" + body + "\n"
	if err := os.WriteFile(path, []byte(content), 0700); err != nil {
		t.Fatalf("write script %q: %v", name, err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %q: %v", path, err)
	}
	if string(got) != want {
		t.Errorf("%s = %q; want %q", path, got, want)
	}
}
