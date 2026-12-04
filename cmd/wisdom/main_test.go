package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"1"}, &out, &errOut); code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errOut.String())
	}
	want := "\"A house divided against itself cannot stand.\"\n  — Abraham Lincoln (#1)\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"abc"}, &out, &errOut); code != 1 {
		t.Fatalf("exit code %d, want 1", code)
	}
	if out.Len() != 0 || !strings.Contains(errOut.String(), "not an integer") {
		t.Fatalf("stdout %q, stderr %q", out.String(), errOut.String())
	}
}

func TestRunVersion(t *testing.T) {
	for _, arg := range []string{"--version", "-v"} {
		var out, errOut bytes.Buffer
		if code := run([]string{arg}, &out, &errOut); code != 0 {
			t.Fatalf("%s: exit code %d", arg, code)
		}
		if out.String() != "wisdom 1.0.0\n" {
			t.Fatalf("%s: got %q", arg, out.String())
		}
	}
}
