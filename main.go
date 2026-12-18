package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type wordCount struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "version" {
		fmt.Fprintln(stdout, "crispy 0.1.0")
		return 0
	}
	if len(args) > 0 && args[0] == "count" {
		rest := args[1:]
		var asJSON, seenTop, bad bool
		var top int
	flags:
		for len(rest) > 0 {
			switch {
			case rest[0] == "--json" && !asJSON:
				asJSON = true
				rest = rest[1:]
			case rest[0] == "--top" && !seenTop:
				seenTop = true
				if len(rest) < 2 {
					bad = true
					break flags
				}
				n, err := strconv.Atoi(rest[1])
				if err != nil || n < 1 {
					bad = true
					break flags
				}
				top = n
				rest = rest[2:]
			default:
				break flags
			}
		}
		if !bad && len(rest) <= 1 {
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
			var list []wordCount
			if top > 0 {
				counts := map[string]int{}
				for _, w := range strings.Fields(text) {
					counts[strings.ToLower(w)]++
				}
				list = make([]wordCount, 0, len(counts))
				for w, c := range counts {
					list = append(list, wordCount{w, c})
				}
				slices.SortFunc(list, func(a, b wordCount) int {
					if a.Count != b.Count {
						return b.Count - a.Count
					}
					return strings.Compare(a.Word, b.Word)
				})
				list = list[:min(top, len(list))]
			}
			if asJSON {
				json.NewEncoder(stdout).Encode(struct {
					Words int         `json:"words"`
					Lines int         `json:"lines"`
					Chars int         `json:"chars"`
					Top   []wordCount `json:"top,omitzero"`
				}{words, lines, chars, list})
				return 0
			}
			fmt.Fprintf(stdout, "words %d  lines %d  chars %d\n", words, lines, chars)
			for _, w := range list {
				fmt.Fprintf(stdout, "%s %d\n", w.Word, w.Count)
			}
			return 0
		}
	}
	fmt.Fprintln(stderr, "usage: crispy <command>")
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
