package app

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunSetupOutputsShellFunction(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := Run([]string{"--setup"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("Run() stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), "rfd()") {
		t.Fatalf("Run() stdout missing shell function: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "readme-finder --print </dev/tty") {
		t.Fatalf("Run() stdout missing print invocation: %q", stdout.String())
	}
}

func TestRunSetupPwshOutputsPowerShellFunction(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := Run([]string{"--setup-pwsh"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("Run() stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), "function rfd") {
		t.Fatalf("Run() stdout missing PowerShell function: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "readme-finder --print") {
		t.Fatalf("Run() stdout missing print invocation: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "Invoke-Expression") {
		t.Fatalf("Run() stdout missing Invoke-Expression: %q", stdout.String())
	}
}
