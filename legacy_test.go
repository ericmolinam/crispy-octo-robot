package main

import "testing"

func TestRunLegacy(t *testing.T) {
	code, stdout, stderr := runArgs("legacy")
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if stdout != "legacy mode\n" {
		t.Errorf("stdout = %q, want %q", stdout, "legacy mode\n")
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}
