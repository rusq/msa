package lix

import (
	"strings"
	"testing"
)

func TestFilterRecordsNoFilters(t *testing.T) {
	input := []byte("service: ChatGPT\nstatus: enabled\n")

	got, err := filterRecords(input, nil)
	if err != nil {
		t.Fatalf("filterRecords() error = %v", err)
	}
	if string(got) != string(input) {
		t.Fatalf("filterRecords() = %q, want %q", got, input)
	}
}

func TestFilterRecordsSingleFilter(t *testing.T) {
	input := []byte(strings.Join([]string{
		"service: ChatGPT\nstatus: enabled",
		"service: Other\nstatus: enabled",
		"",
	}, "\n\n"))

	got, err := filterRecords(input, []string{"ChatGPT"})
	if err != nil {
		t.Fatalf("filterRecords() error = %v", err)
	}
	want := "service: ChatGPT\nstatus: enabled\n"
	if string(got) != want {
		t.Fatalf("filterRecords() = %q, want %q", got, want)
	}
}

func TestFilterRecordsMultipleFilters(t *testing.T) {
	input := []byte(strings.Join([]string{
		"service: ChatGPT\nstatus: enabled",
		"service: Other\nstatus: enabled",
		"service: Calendar\nstatus: disabled",
		"",
	}, "\n\n"))

	got, err := filterRecords(input, []string{"ChatGPT", "Calendar"})
	if err != nil {
		t.Fatalf("filterRecords() error = %v", err)
	}
	want := strings.Join([]string{
		"service: ChatGPT\nstatus: enabled",
		"service: Calendar\nstatus: disabled",
	}, "\n\n") + "\n"
	if string(got) != want {
		t.Fatalf("filterRecords() = %q, want %q", got, want)
	}
}

func TestFilterRecordsNoMatches(t *testing.T) {
	input := []byte("service: ChatGPT\nstatus: enabled\n")

	got, err := filterRecords(input, []string{"Missing"})
	if err != nil {
		t.Fatalf("filterRecords() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("filterRecords() = %q, want empty output", got)
	}
}

func TestFilterRecordsInvalidRegexp(t *testing.T) {
	_, err := filterRecords([]byte("service: ChatGPT\n"), []string{"["})
	if err == nil {
		t.Fatal("filterRecords() error = nil, want invalid regexp error")
	}
}

func TestFilterRecordsPreservesRecordFormatting(t *testing.T) {
	input := []byte("service: ChatGPT\n\tbundle: com.openai.chat\n  status: enabled\n\nservice: Other\nstatus: disabled\n")

	got, err := filterRecords(input, []string{"bundle: com\\.openai"})
	if err != nil {
		t.Fatalf("filterRecords() error = %v", err)
	}
	want := "service: ChatGPT\n\tbundle: com.openai.chat\n  status: enabled\n"
	if string(got) != want {
		t.Fatalf("filterRecords() = %q, want %q", got, want)
	}
}
