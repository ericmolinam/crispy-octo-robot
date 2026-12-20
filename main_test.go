package main

import (
	"bytes"
	"errors"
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

func TestRunUpperArgs(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"upper", "héllo"}, "HÉLLO\n"},
		{[]string{"upper", "hello", "wörld"}, "HELLO WÖRLD\n"},
	}
	for _, tt := range tests {
		code, stdout, stderr := runArgs(tt.args...)
		if code != 0 {
			t.Errorf("%q: exit code = %d, want 0", tt.args, code)
		}
		if stdout != tt.want {
			t.Errorf("%q: stdout = %q, want %q", tt.args, stdout, tt.want)
		}
		if stderr != "" {
			t.Errorf("%q: stderr = %q, want empty", tt.args, stderr)
		}
	}
}

func TestRunUpperStdin(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"héllo\nworld\n", "HÉLLO\nWORLD\n"},
		{"a\nb", "A\nB"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run([]string{"upper"}, strings.NewReader(tt.in), &stdout, &stderr)
		if code != 0 {
			t.Errorf("%q: exit code = %d, want 0", tt.in, code)
		}
		if stdout.String() != tt.want {
			t.Errorf("%q: stdout = %q, want %q", tt.in, stdout.String(), tt.want)
		}
		if stderr.String() != "" {
			t.Errorf("%q: stderr = %q, want empty", tt.in, stderr.String())
		}
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestRunUpperStdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"upper"}, errReader{}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if stderr.String() == "" {
		t.Error("stderr is empty, want an error line")
	}
}

func TestRunTrimArgs(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"trim", "  a  b  "}, "a  b\n"},
		{[]string{"trim", "\t a \t"}, "a\n"},
		{[]string{"trim", "  a", "b  "}, "a b\n"},
		{[]string{"trim", "  a  \n\tb\t"}, "a\nb\n"},
	}
	for _, tt := range tests {
		code, stdout, stderr := runArgs(tt.args...)
		if code != 0 {
			t.Errorf("%q: exit code = %d, want 0", tt.args, code)
		}
		if stdout != tt.want {
			t.Errorf("%q: stdout = %q, want %q", tt.args, stdout, tt.want)
		}
		if stderr != "" {
			t.Errorf("%q: stderr = %q, want empty", tt.args, stderr)
		}
	}
}

func TestRunTrimStdin(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"  a  \n\n\tb\t\n", "a\n\nb\n"},
		{" a \n b ", "a\nb"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run([]string{"trim"}, strings.NewReader(tt.in), &stdout, &stderr)
		if code != 0 {
			t.Errorf("%q: exit code = %d, want 0", tt.in, code)
		}
		if stdout.String() != tt.want {
			t.Errorf("%q: stdout = %q, want %q", tt.in, stdout.String(), tt.want)
		}
		if stderr.String() != "" {
			t.Errorf("%q: stderr = %q, want empty", tt.in, stderr.String())
		}
	}
}

func TestRunTrimStdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"trim"}, errReader{}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if stderr.String() == "" {
		t.Error("stderr is empty, want an error line")
	}
}

const padUsage = "usage: crispy pad <width> [text]\n"

func TestRunPadArgs(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"pad", "5", "\u00e9"}, "\u00e9    \n"},
		{[]string{"pad", "3", "  ab  "}, "ab \n"},
		{[]string{"pad", "4", "a", "b"}, "a b \n"},
		{[]string{"pad", "2", "abcd"}, "abcd\n"},
		{[]string{"pad", "0", "a"}, "a\n"},
	}
	for _, tt := range tests {
		code, stdout, stderr := runArgs(tt.args...)
		if code != 0 {
			t.Errorf("%q: exit code = %d, want 0", tt.args, code)
		}
		if stdout != tt.want {
			t.Errorf("%q: stdout = %q, want %q", tt.args, stdout, tt.want)
		}
		if stderr != "" {
			t.Errorf("%q: stderr = %q, want empty", tt.args, stderr)
		}
	}
}

func TestRunPadBadWidth(t *testing.T) {
	tests := [][]string{
		{"pad"},
		{"pad", "-1"},
		{"pad", "abc", "x"},
		{"pad", "1.5", "x"},
		{"pad", "", "x"},
	}
	for _, args := range tests {
		code, stdout, stderr := runArgs(args...)
		if code != 2 {
			t.Errorf("%q: exit code = %d, want 2", args, code)
		}
		if stdout != "" {
			t.Errorf("%q: stdout = %q, want empty", args, stdout)
		}
		if stderr != padUsage {
			t.Errorf("%q: stderr = %q, want %q", args, stderr, padUsage)
		}
	}
}

func TestRunPadStdin(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"  a  \n\nb\u00e9\n", "a  \n   \nb\u00e9 \n"},
		{"a\nb", "a  \nb  "},
		{"", ""},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run([]string{"pad", "3"}, strings.NewReader(tt.in), &stdout, &stderr)
		if code != 0 {
			t.Errorf("%q: exit code = %d, want 0", tt.in, code)
		}
		if stdout.String() != tt.want {
			t.Errorf("%q: stdout = %q, want %q", tt.in, stdout.String(), tt.want)
		}
		if stderr.String() != "" {
			t.Errorf("%q: stderr = %q, want empty", tt.in, stderr.String())
		}
	}
}

func TestRunPadStdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"pad", "3"}, errReader{}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if !strings.HasPrefix(stderr.String(), "crispy pad: ") {
		t.Errorf("stderr = %q, want prefix %q", stderr.String(), "crispy pad: ")
	}
}
