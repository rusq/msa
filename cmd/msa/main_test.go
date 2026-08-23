package main

import (
	"context"
	"log/slog"
	"os"
	"runtime/trace"
	"sync"
	"testing"

	"github.com/rusq/msa/cmd/msa/internal/cfg"
	"github.com/rusq/msa/cmd/msa/internal/golang/base"
)

func TestUPSCommandRegistered(t *testing.T) {
	for _, cmd := range base.CmdMsa.Commands {
		if cmd.Name() == "ups" {
			return
		}
	}
	t.Fatal("ups command is not registered")
}

type captureHandler struct {
	mu      *sync.Mutex
	records *[]slog.Record
	attrs   []slog.Attr
}

func newCaptureHandler() *captureHandler {
	return &captureHandler{
		mu:      &sync.Mutex{},
		records: &[]slog.Record{},
	}
}

func (h *captureHandler) Enabled(context.Context, slog.Level) bool {
	return true
}

func (h *captureHandler) Handle(_ context.Context, record slog.Record) error {
	for _, attr := range h.attrs {
		record.AddAttrs(attr)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	*h.records = append(*h.records, record.Clone())
	return nil
}

func (h *captureHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.attrs = append(append([]slog.Attr{}, h.attrs...), attrs...)
	return &next
}

func (h *captureHandler) WithGroup(string) slog.Handler {
	return h
}

func (h *captureHandler) hasAttr(key, value string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, record := range *h.records {
		found := false
		record.Attrs(func(attr slog.Attr) bool {
			if attr.Key == key && attr.Value.String() == value {
				found = true
				return false
			}
			return true
		})
		if found {
			return true
		}
	}
	return false
}

func TestInvokeStoresCommandLogger(t *testing.T) {
	origTraceFile := cfg.TraceFile
	origLogFile := cfg.LogFile
	origJSONHandler := cfg.JsonHandler
	origVerbose := cfg.Verbose
	origLog := cfg.Log
	origDefault := slog.Default()
	t.Cleanup(func() {
		cfg.TraceFile = origTraceFile
		cfg.LogFile = origLogFile
		cfg.JsonHandler = origJSONHandler
		cfg.Verbose = origVerbose
		cfg.Log = origLog
		slog.SetDefault(origDefault)
	})

	cfg.TraceFile = ""
	cfg.LogFile = ""
	cfg.JsonHandler = false
	cfg.Verbose = false

	handler := newCaptureHandler()
	slog.SetDefault(slog.New(handler))

	cmd := &base.Command{
		UsageLine:   "msa fake",
		CustomFlags: true,
		Run: func(context.Context, *base.Command, []string) error {
			cfg.Log.Info("running")
			return nil
		},
	}

	if err := invoke(cmd, []string{"fake"}); err != nil {
		t.Fatalf("invoke() error = %v; want nil", err)
	}
	if !handler.hasAttr("command", "fake") {
		t.Fatal("cfg.Log record does not include command=fake")
	}
}

func TestInitTraceReturnsStartError(t *testing.T) {
	traceFile, err := os.CreateTemp(t.TempDir(), "active-trace-*.out")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	defer traceFile.Close()

	if err := trace.Start(traceFile); err != nil {
		t.Skipf("trace already active: %v", err)
	}
	defer trace.Stop()

	err = initTrace(t.TempDir() + "/nested-trace.out")
	if err == nil {
		t.Fatal("initTrace() error = nil; want trace.Start error")
	}
}
