package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

func trimLines(text string) []string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.Trim(line, " \t")
	}
	return lines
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
	if len(args) > 0 && args[0] == "trim" {
		text := strings.Join(args[1:], " ") + "\n"
		if len(args) == 1 {
			data, err := io.ReadAll(stdin)
			if err != nil {
				fmt.Fprintln(stderr, "crispy trim:", err)
				return 1
			}
			text = string(data)
		}
		fmt.Fprint(stdout, strings.Join(trimLines(text), "\n"))
		return 0
	}
	if len(args) > 0 && args[0] == "pad" {
		const padUsage = "usage: crispy pad <width> [text]"
		if len(args) < 2 {
			fmt.Fprintln(stderr, padUsage)
			return 2
		}
		width, err := strconv.Atoi(args[1])
		if err != nil || width < 0 {
			fmt.Fprintln(stderr, padUsage)
			return 2
		}
		text := strings.Join(args[2:], " ") + "\n"
		if len(args) == 2 {
			data, err := io.ReadAll(stdin)
			if err != nil {
				fmt.Fprintln(stderr, "crispy pad:", err)
				return 1
			}
			text = string(data)
		}
		lines := trimLines(text)
		endsLine := text == "" || strings.HasSuffix(text, "\n")
		if endsLine {
			lines = lines[:len(lines)-1]
		}
		for i, line := range lines {
			if n := utf8.RuneCountInString(line); n < width {
				lines[i] = line + strings.Repeat(" ", width-n)
			}
		}
		if endsLine {
			lines = append(lines, "")
		}
		fmt.Fprint(stdout, strings.Join(lines, "\n"))
		return 0
	}
	fmt.Fprintln(stderr, "usage: crispy <command>")
	return 2
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
