package main

import (
    "fmt"
    "io"
)

// This file keeps the 4-space indentation of the old code base. Do not run gofmt on it.
func runLegacy(stdout io.Writer) int {
    fmt.Fprintln(stdout, "legacy mode")
    return 0
}
