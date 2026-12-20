package main

import (
	"bytes"
	"errors"
	"slices"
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

func TestRunLowerArgs(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"lower", "HÉLLO"}, "héllo\n"},
		{[]string{"lower", "HELLO", "WÖRLD"}, "hello wörld\n"},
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

func TestRunLowerStdin(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"HÉLLO\nWORLD\n", "héllo\nworld\n"},
		{"A\nB", "a\nb"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run([]string{"lower"}, strings.NewReader(tt.in), &stdout, &stderr)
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

func TestRunLowerStdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"lower"}, errReader{}, &stdout, &stderr)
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

func TestRunTitleArgs(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"title", "hELLO", "wORLD"}, "Hello World\n"},
		{[]string{"title", "élan"}, "Élan\n"},
		{[]string{"title", "ÉLAN"}, "Élan\n"},
		{[]string{"title", "a  b\tc"}, "A  B\tC\n"},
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

func TestRunTitleStdin(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"hELLO  wORLD\nélan\n", "Hello  World\nÉlan\n"},
		{" x\ty", " X\tY"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run([]string{"title"}, strings.NewReader(tt.in), &stdout, &stderr)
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

func TestRunTitleStdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"title"}, errReader{}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if want := "crispy title: boom\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunSnakeArgs(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"snake", "Hello", "Big", "World"}, "hello_big_world\n"},
		{[]string{"snake", "Hello Big  World"}, "hello_big_world\n"},
		{[]string{"snake", "a\tb"}, "a_b\n"},
		{[]string{"snake", "ÉLAN Vital"}, "élan_vital\n"},
		{[]string{"snake", "helloWorld"}, "hello_world\n"},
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

func TestRunSnakeStdin(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Hello Big\n World\n", "hello_big_world\n"},
		{"  \n", "\n"},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run([]string{"snake"}, strings.NewReader(tt.in), &stdout, &stderr)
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

func TestRunSnakeStdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"snake"}, errReader{}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if want := "crispy snake: boom\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunKebabArgs(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"kebab", "Hello World"}, "hello-world\n"},
		{[]string{"kebab", "helloWorld"}, "hello-world\n"},
		{[]string{"kebab", "Hello", "Big", "", "World"}, "hello-big-world\n"},
		{[]string{"kebab", "ÉLAN Vital"}, "élan-vital\n"},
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

func TestRunKebabStdin(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Hello World\nfooBar\n", "hello-world\nfoo-bar\n"},
		{"a\nb", "a\nb\n"},
		{"  \n", "\n"},
		{"", ""},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run([]string{"kebab"}, strings.NewReader(tt.in), &stdout, &stderr)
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

func TestRunKebabStdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"kebab"}, errReader{}, &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if want := "crispy kebab: boom\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunSnakeKebabSameWords(t *testing.T) {
	for _, text := range []string{"Hello World", "helloWorld", "ÉLAN  vital", "a\tb"} {
		_, snakeOut, _ := runArgs("snake", text)
		_, kebabOut, _ := runArgs("kebab", text)
		snakeWords := strings.Split(strings.TrimSuffix(snakeOut, "\n"), "_")
		kebabWords := strings.Split(strings.TrimSuffix(kebabOut, "\n"), "-")
		if !slices.Equal(snakeWords, kebabWords) {
			t.Errorf("%q: snake words = %q, kebab words = %q", text, snakeWords, kebabWords)
		}
	}
}
