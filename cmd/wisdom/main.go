// Command wisdom prints a famous quote and its author.
//
// Usage:
//
//	wisdom             print a random quote
//	wisdom N           print quote #N (1-based; N larger than the total wraps around)
//	wisdom --version   print the version
package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"

	quotebox "github.com/TechieQuokka/quote-box"
)

const (
	name    = "wisdom"
	version = "1.0.0"
	usage   = "usage: wisdom [N | --version]  (N is a positive integer)"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v") {
		fmt.Fprintln(stdout, name, version)
		return 0
	}

	quotes, err := quotebox.Load()
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	idx, err := quotebox.SelectIndex(args, len(quotes), rand.IntN)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		fmt.Fprintln(stderr, usage)
		return 1
	}

	q := quotes[idx]
	fmt.Fprintf(stdout, "\"%s\"\n  — %s (#%d)\n", q.Text, q.Author, idx+1)
	return 0
}
