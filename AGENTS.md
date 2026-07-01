# Repository Guidelines

## Project Structure & Module Organization

- `go.mod` declares the module and Go version.
- `cmd/msa/main.go` is the CLI entry point, command dispatch loop, logging, tracing, and signal handling.
- `cmd/msa/internal/cfg` holds shared configuration, environment-derived defaults, and common flags.
- `cmd/msa/internal/runtime` wraps process execution behavior such as sudo handling.
- `cmd/msa/internal/lix` contains the current `lix` command group and subcommands.
- `cmd/msa/internal/golang/base` and `cmd/msa/internal/golang/help` provide the command framework and help rendering.

Add new user-facing commands under `cmd/msa/internal/<domain>` and register them in `cmd/msa/main.go`.

## Build, Test, and Development Commands

- `go build ./cmd/msa` builds the CLI package.
- `go run ./cmd/msa help` runs the CLI help locally.
- `go run ./cmd/msa lix ls` runs the current Login Items & Extensions listing command.
- `go test ./...` runs all package tests.
- `gofmt -w <files>` formats edited Go files before committing.

The `lix ls` command shells out to macOS `sfltool dumpbtm` and may invoke sudo depending on runtime configuration.

## Coding Style & Naming Conventions

Use standard Go formatting: tabs for indentation, `gofmt` for layout, and short lowercase package names. Keep command packages grouped by domain, for example `internal/lix`.

Command variables follow the existing pattern: exported top-level command groups such as `CmdDoSomething`, unexported subcommands such as `cmdLS`, and runners such as `runLS`.

Prefer `context.Context`-aware functions for command execution. Use `slog` for logging and shared flags from `cfg.SetBaseFlags` unless a command truly needs custom parsing.

## Testing Guidelines

There are currently no test files. Add tests next to the package under test with the standard `_test.go` suffix. Use table-driven tests for command parsing, status behavior, and helpers. For command runners that execute external tools, isolate process execution behind fakes rather than invoking macOS utilities directly.

When writing tests, prefer Go best practices such as `t.Helper()`, `t.Cleanup()`, and `t.Parallel()` where appropriate. Do not create unnecessary top level functions for the test cases. Use subtests for table-driven tests and avoid global state. Use `t.Run` to create subtests for each test case.  The test for a function X should be named `TestX`, and subtests should be named after the specific case being tested. For example, `TestX` could have subtests like `t.Run("case1", func(t *testing.T) { ... })` and `t.Run("case2", func(t *testing.T) { ... })`.  The table-driven tests would have a structure similar to the following:

```go
func TestX(t *testing.T) {
    tests := []struct {
        name string
        input string
        want string
    }{
        {
            name: "case1",
            input: "input1",
            want: "output1",
        },
        {
            name: "case2",
            input: "input2",
            want: "output2",
        },
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := X(tt.input)
            if got != tt.want {
                t.Errorf("X(%q) = %q; want %q", tt.input, got, tt.want)
            }
        })
    }
}
```

Run `go test ./...` before opening a pull request.

## Commit & Pull Request Guidelines

Git history is not available in this checkout, so use clear, imperative commit subjects such as `add lix listing command` or `fix trace file cleanup`.

Pull requests should include a short description, the commands run for verification, any linked issue, and screenshots or terminal output when CLI behavior changes. Call out macOS-specific behavior and sudo requirements when relevant.

## Security & Configuration Tips

Runtime behavior can be affected by `TRACE_FILE`, `LOG_FILE`, `JSON_LOG`, and `DEBUG`. Avoid committing generated logs, traces, or local machine artifacts such as `.DS_Store`.
