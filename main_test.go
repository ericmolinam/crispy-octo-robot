package main

import (
	"bytes"
	"strings"
	"testing"
)

const usage = "usage: crispy <command>\n"

func runArgs(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(""), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunVersion(t *testing.T) {
	code, stdout, stderr := runArgs("version")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if stdout != "crispy 0.1.0\n" {
		t.Errorf("stdout = %q, want %q", stdout, "crispy 0.1.0\n")
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

func TestRunNoArgs(t *testing.T) {
	code, stdout, stderr := runArgs()
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if stderr != usage {
		t.Errorf("stderr = %q, want %q", stderr, usage)
	}
}

func TestRunReverseRunes(t *testing.T) {
	code, stdout, stderr := runArgs("reverse", "h\u00e9llo")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if stdout != "oll\u00e9h\n" {
		t.Errorf("stdout = %q, want %q", stdout, "oll\u00e9h\n")
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

func TestRunReverseJoinsArgs(t *testing.T) {
	code, stdout, stderr := runArgs("reverse", "ab", "cd")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if stdout != "dc ba\n" {
		t.Errorf("stdout = %q, want %q", stdout, "dc ba\n")
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

func TestRunReverseNoText(t *testing.T) {
	code, stdout, stderr := runArgs("reverse")
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if stderr != "usage: crispy reverse <text>\n" {
		t.Errorf("stderr = %q, want %q", stderr, "usage: crispy reverse <text>\n")
	}
}

func TestRunUnknownCommand(t *testing.T) {
	code, stdout, stderr := runArgs("nope")
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if stderr != usage {
		t.Errorf("stderr = %q, want %q", stderr, usage)
	}
}
