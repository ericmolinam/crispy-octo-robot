package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "version" {
		fmt.Fprintln(stdout, "crispy 0.1.0")
		return 0
	}
	if len(args) > 0 && args[0] == "count" {
		if len(args) > 2 {
			fmt.Fprintln(stderr, "usage: crispy <command>")
			return 2
		}
		var text string
		if len(args) == 2 {
			text = args[1]
		} else {
			b, err := io.ReadAll(stdin)
			if err != nil {
				fmt.Fprintf(stderr, "crispy count: %v\n", err)
				return 1
			}
			text = string(b)
		}
		lines := strings.Count(text, "\n")
		if text != "" && !strings.HasSuffix(text, "\n") {
			lines++
		}
		fmt.Fprintf(stdout, "words %d  lines %d  chars %d\n", len(strings.Fields(text)), lines, utf8.RuneCountInString(text))
		return 0
	}
	fmt.Fprintln(stderr, "usage: crispy <command>")
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
