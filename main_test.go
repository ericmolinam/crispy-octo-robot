package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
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

func TestRunCount(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"", "words 0  lines 0  chars 0\n"},
		{"hello world", "words 2  lines 1  chars 11\n"},
		{"a\nb\n", "words 2  lines 2  chars 4\n"},
		{"a\nb", "words 2  lines 2  chars 3\n"},
		{"\n", "words 0  lines 1  chars 1\n"},
		{"  \t ", "words 0  lines 1  chars 4\n"},
		{"  a \t b\n\nc  ", "words 3  lines 3  chars 12\n"},
		{"日本語 テキスト", "words 2  lines 1  chars 8\n"},
		{"héllo wörld\n", "words 2  lines 1  chars 12\n"},
	}
	for _, tt := range tests {
		code, stdout, stderr := runArgs("count", tt.text)
		if code != 0 {
			t.Errorf("count %q: exit code = %d, want 0", tt.text, code)
		}
		if stdout != tt.want {
			t.Errorf("count %q: stdout = %q, want %q", tt.text, stdout, tt.want)
		}
		if stderr != "" {
			t.Errorf("count %q: stderr = %q, want empty", tt.text, stderr)
		}
	}
}

func TestRunCountStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"count"}, strings.NewReader("one two\nthree\n"), &stdout, &stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if want := "words 3  lines 2  chars 14\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.String() != "" {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}

	code, out, errOut := runArgs("count")
	if code != 0 {
		t.Errorf("empty stdin: exit code = %d, want 0", code)
	}
	if want := "words 0  lines 0  chars 0\n"; out != want {
		t.Errorf("empty stdin: stdout = %q, want %q", out, want)
	}
	if errOut != "" {
		t.Errorf("empty stdin: stderr = %q, want empty", errOut)
	}
}

func TestRunCountStdinError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"count"}, iotest.ErrReader(errors.New("boom")), &stdout, &stderr)
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if stdout.String() != "" {
		t.Errorf("stdout = %q, want empty", stdout.String())
	}
	if want := "crispy count: boom\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunCountTooManyArgs(t *testing.T) {
	code, stdout, stderr := runArgs("count", "a", "b")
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

func TestRunCountJSON(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"", `{"words":0,"lines":0,"chars":0}` + "\n"},
		{"hello world", `{"words":2,"lines":1,"chars":11}` + "\n"},
		{"a\nb\n", `{"words":2,"lines":2,"chars":4}` + "\n"},
		{"a\nb", `{"words":2,"lines":2,"chars":3}` + "\n"},
		{"\n", `{"words":0,"lines":1,"chars":1}` + "\n"},
		{"  \t ", `{"words":0,"lines":1,"chars":4}` + "\n"},
		{"  a \t b\n\nc  ", `{"words":3,"lines":3,"chars":12}` + "\n"},
		{"日本語 テキスト", `{"words":2,"lines":1,"chars":8}` + "\n"},
		{"héllo wörld\n", `{"words":2,"lines":1,"chars":12}` + "\n"},
	}
	for _, tt := range tests {
		code, stdout, stderr := runArgs("count", "--json", tt.text)
		if code != 0 {
			t.Errorf("count --json %q: exit code = %d, want 0", tt.text, code)
		}
		if stdout != tt.want {
			t.Errorf("count --json %q: stdout = %q, want %q", tt.text, stdout, tt.want)
		}
		if stderr != "" {
			t.Errorf("count --json %q: stderr = %q, want empty", tt.text, stderr)
		}
	}
}

func TestRunCountJSONStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"count", "--json"}, strings.NewReader("one two\nthree\n"), &stdout, &stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if want := `{"words":3,"lines":2,"chars":14}` + "\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.String() != "" {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}

	code, out, errOut := runArgs("count", "--json")
	if code != 0 {
		t.Errorf("empty stdin: exit code = %d, want 0", code)
	}
	if want := `{"words":0,"lines":0,"chars":0}` + "\n"; out != want {
		t.Errorf("empty stdin: stdout = %q, want %q", out, want)
	}
	if errOut != "" {
		t.Errorf("empty stdin: stderr = %q, want empty", errOut)
	}
}

func TestRunCountJSONTooManyArgs(t *testing.T) {
	code, stdout, stderr := runArgs("count", "--json", "a", "b")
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

func TestRunCountTopBadN(t *testing.T) {
	tests := [][]string{
		{"count", "--top"},
		{"count", "--top", "0", "a"},
		{"count", "--top", "-1", "a"},
		{"count", "--top", "x", "a"},
		{"count", "--top", "2", "a", "b"},
	}
	for _, args := range tests {
		code, stdout, stderr := runArgs(args...)
		if code != 2 {
			t.Errorf("%q: exit code = %d, want 2", args, code)
		}
		if stdout != "" {
			t.Errorf("%q: stdout = %q, want empty", args, stdout)
		}
		if stderr != usage {
			t.Errorf("%q: stderr = %q, want %q", args, stderr, usage)
		}
	}
}

func TestRunCountTop(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"--top", "1", "The the THE"}, "words 3  lines 1  chars 11\nthe 3\n"},
		{[]string{"--top", "2", "b a c b a"}, "words 5  lines 1  chars 9\na 2\nb 2\n"},
		{[]string{"--top", "3", "the cat The dog the Cat"}, "words 6  lines 1  chars 23\nthe 3\ncat 2\ndog 1\n"},
		{[]string{"--top", "5", "x y"}, "words 2  lines 1  chars 3\nx 1\ny 1\n"},
		{[]string{"--top", "1", ""}, "words 0  lines 0  chars 0\n"},
	}
	for _, tt := range tests {
		code, stdout, stderr := runArgs(append([]string{"count"}, tt.args...)...)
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

func TestRunCountTopStdin(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"count", "--top", "1"}, strings.NewReader("one two\none\n"), &stdout, &stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if want := "words 3  lines 2  chars 12\none 2\n"; stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if stderr.String() != "" {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunCountTopJSON(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"--json", "--top", "2", "b a B c"}, `{"words":4,"lines":1,"chars":7,"top":[{"word":"b","count":2},{"word":"a","count":1}]}` + "\n"},
		{[]string{"--top", "2", "--json", "b a B c"}, `{"words":4,"lines":1,"chars":7,"top":[{"word":"b","count":2},{"word":"a","count":1}]}` + "\n"},
		{[]string{"--json", "--top", "1", ""}, `{"words":0,"lines":0,"chars":0,"top":[]}` + "\n"},
	}
	for _, tt := range tests {
		code, stdout, stderr := runArgs(append([]string{"count"}, tt.args...)...)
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
