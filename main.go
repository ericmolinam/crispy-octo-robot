package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func lower(s string) string {
	return strings.ToLower(s)
}

func splitWord(s string) (space, word, rest string) {
	i := strings.IndexFunc(s, func(r rune) bool { return !unicode.IsSpace(r) })
	if i < 0 {
		return s, "", ""
	}
	space, s = s[:i], s[i:]
	end := strings.IndexFunc(s, unicode.IsSpace)
	if end < 0 {
		end = len(s)
	}
	return space, s[:end], s[end:]
}

func title(s string) string {
	var b strings.Builder
	for len(s) > 0 {
		var space, word string
		space, word, s = splitWord(s)
		b.WriteString(space)
		if word != "" {
			r, size := utf8.DecodeRuneInString(word)
			b.WriteRune(unicode.ToUpper(r))
			b.WriteString(lower(word[size:]))
		}
	}
	return b.String()
}

func words(s string) []string {
	var out []string
	for len(s) > 0 {
		var word string
		_, word, s = splitWord(s)
		start := 0
		var prev rune
		for i, r := range word {
			if i > 0 && unicode.IsLower(prev) && unicode.IsUpper(r) {
				out = append(out, word[start:i])
				start = i
			}
			prev = r
		}
		if word != "" {
			out = append(out, word[start:])
		}
	}
	for i, w := range out {
		out[i] = lower(w)
	}
	return out
}

func snake(s string) string {
	return strings.Join(words(s), "_")
}

func kebab(s string) string {
	return strings.Join(words(s), "-")
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "version" {
		fmt.Fprintln(stdout, "crispy 0.1.0")
		return 0
	}
	if len(args) > 0 && args[0] == "upper" {
		if len(args) > 1 {
			fmt.Fprintln(stdout, strings.ToUpper(strings.Join(args[1:], " ")))
			return 0
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "crispy upper:", err)
			return 1
		}
		fmt.Fprint(stdout, strings.ToUpper(string(data)))
		return 0
	}
	if len(args) > 0 && args[0] == "lower" {
		if len(args) > 1 {
			fmt.Fprintln(stdout, lower(strings.Join(args[1:], " ")))
			return 0
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "crispy lower:", err)
			return 1
		}
		fmt.Fprint(stdout, lower(string(data)))
		return 0
	}
	if len(args) > 0 && args[0] == "title" {
		if len(args) > 1 {
			fmt.Fprintln(stdout, title(strings.Join(args[1:], " ")))
			return 0
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "crispy title:", err)
			return 1
		}
		fmt.Fprint(stdout, title(string(data)))
		return 0
	}
	if len(args) > 0 && args[0] == "snake" {
		if len(args) > 1 {
			fmt.Fprintln(stdout, snake(strings.Join(args[1:], " ")))
			return 0
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "crispy snake:", err)
			return 1
		}
		fmt.Fprintln(stdout, snake(string(data)))
		return 0
	}
	if len(args) > 0 && args[0] == "kebab" {
		if len(args) > 1 {
			fmt.Fprintln(stdout, kebab(strings.Join(args[1:], " ")))
			return 0
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "crispy kebab:", err)
			return 1
		}
		for line := range strings.Lines(string(data)) {
			fmt.Fprintln(stdout, kebab(line))
		}
		return 0
	}
	if len(args) > 0 && args[0] == "reverse" {
		if len(args) < 2 {
			fmt.Fprintln(stderr, "usage: crispy reverse <text>")
			return 2
		}
		r := []rune(strings.Join(args[1:], " "))
		slices.Reverse(r)
		fmt.Fprintln(stdout, string(r))
		return 0
	}
	fmt.Fprintln(stderr, "usage: crispy <command>")
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
