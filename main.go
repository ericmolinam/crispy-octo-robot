package main

import (
	"encoding/json"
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
		rest := args[1:]
		asJSON := len(rest) > 0 && rest[0] == "--json"
		if asJSON {
			rest = rest[1:]
		}
		if len(rest) <= 1 {
			var text string
			if len(rest) == 1 {
				text = rest[0]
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
			words := len(strings.Fields(text))
			chars := utf8.RuneCountInString(text)
			if asJSON {
				json.NewEncoder(stdout).Encode(struct {
					Words int `json:"words"`
					Lines int `json:"lines"`
					Chars int `json:"chars"`
				}{words, lines, chars})
				return 0
			}
			fmt.Fprintf(stdout, "words %d  lines %d  chars %d\n", words, lines, chars)
			return 0
		}
	}
	fmt.Fprintln(stderr, "usage: crispy <command>")
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
