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

func TestRot13(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Hello", "Uryyb"},
		{"abcmnzABCMNZ", "nopzamNOPZAM"},
		{"a1 b2, c3!", "n1 o2, p3!"},
		{"é ñ Ω", "é ñ Ω"},
		{"a\xffb", "n\xffo"},
		{"a\nb\n", "n\no\n"},
	}
	for _, tt := range tests {
		if got := rot13(tt.in); got != tt.want {
			t.Errorf("rot13(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestRot13RoundTrip(t *testing.T) {
	inputs := []string{
		"",
		"Hello, World! 123",
		"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",
		"héllo é",
		"line1\nline2\n",
		"a\xffb",
	}
	for _, in := range inputs {
		if got := rot13(rot13(in)); got != in {
			t.Errorf("rot13(rot13(%q)) = %q, want the input", in, got)
		}
	}
}

func TestRunRot13Args(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"rot13", "Hello"}, "Uryyb\n"},
		{[]string{"rot13", "Hello", "World"}, "Uryyb Jbeyq\n"},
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

func TestRunRot13Stdin(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Hello\nWorld\n", "Uryyb\nJbeyq\n"},
		{"a\nb", "n\no"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run([]string{"rot13"}, strings.NewReader(tt.in), &stdout, &stderr)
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

func TestRunRot13StdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"rot13"}, errReader{}, &stdout, &stderr)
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
