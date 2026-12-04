// Command quote prints a famous quote and its author.
//
// Usage:
//
//	quote      print a random quote
//	quote N    print quote #N (1-based; N larger than the total wraps around)
package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"

	quotebox "github.com/TechieQuokka/quote-box"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	quotes, err := quotebox.Load()
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	idx, err := quotebox.SelectIndex(args, len(quotes), rand.IntN)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		fmt.Fprintln(stderr, "usage: quote [N]  (N is a positive integer)")
		return 1
	}

	q := quotes[idx]
	fmt.Fprintf(stdout, "\"%s\"\n  — %s (#%d)\n", q.Text, q.Author, idx+1)
	return 0
}
