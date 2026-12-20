package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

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
			fmt.Fprintln(stdout, strings.ToLower(strings.Join(args[1:], " ")))
			return 0
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "crispy lower:", err)
			return 1
		}
		fmt.Fprint(stdout, strings.ToLower(string(data)))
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
