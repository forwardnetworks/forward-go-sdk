package main

import (
	"bytes"
	"testing"
)

// A script that runs the generator tells "the files differ" (1) from "it was called wrongly" (2) and "it could not
// generate" (3) by exit status alone, so an unknown flag must be a usage error and never read as a difference.
func TestAnUnknownFlagIsAUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if got := run([]string{"-no-such-flag"}, &stdout, &stderr); got != exitUsage {
		t.Errorf("exit status %d, want %d (usage); stderr %q", got, exitUsage, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout %q, want nothing", stdout.String())
	}
}
