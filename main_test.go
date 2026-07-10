package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPrintsPassword(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--length", "12", "--seed", "3"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	password := strings.TrimSpace(stdout.String())
	if got := len([]rune(password)); got != 12 {
		t.Fatalf("password length = %d, want 12", got)
	}
}

func TestRunRejectsShortLength(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--length", "2", "--seed", "3"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "length out of range") {
		t.Fatalf("stderr = %q, want length error", stderr.String())
	}
}

func TestRunRejectsPositionalArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"extra"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unexpected positional arguments") {
		t.Fatalf("stderr = %q, want positional error", stderr.String())
	}
}
