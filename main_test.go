package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantStart int
		wantCount int
		wantErr   bool
	}{
		{name: "defaults", args: nil, wantStart: 0, wantCount: 10},
		{name: "start and limit", args: []string{"100", "--limit", "50"}, wantStart: 100, wantCount: 50},
		{name: "limit before start", args: []string{"--limit=3", "7"}, wantStart: 7, wantCount: 3},
		{name: "short limit", args: []string{"-l", "4"}, wantStart: 0, wantCount: 4},
		{name: "negative start", args: []string{"-1"}, wantErr: true},
		{name: "zero limit", args: []string{"--limit", "0"}, wantErr: true},
		{name: "missing limit", args: []string{"--limit"}, wantErr: true},
		{name: "unknown flag", args: []string{"--fast"}, wantErr: true},
		{name: "two starts", args: []string{"1", "2"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, count, err := parseArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseArgs(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if start != tt.wantStart || count != tt.wantCount {
				t.Fatalf("parseArgs(%v) = (%d, %d), want (%d, %d)", tt.args, start, count, tt.wantStart, tt.wantCount)
			}
		})
	}
}

func TestRunPrintsRange(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"10", "--limit", "3"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit = %d, want 0; stderr = %q", code, stderr.String())
	}
	if got, want := stdout.String(), "55\n89\n144\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunAcceptsLimitAfterStart(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"100", "--limit", "2"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit = %d, want 0; stderr = %q", code, stderr.String())
	}
	const want = "354224848179261915075\n573147844013817084101\n"
	if got := stdout.String(); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestRunRejectsZeroLimit(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--limit", "0"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run exit = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "count must be positive") {
		t.Fatalf("stderr = %q, want count error", stderr.String())
	}
}
