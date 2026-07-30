package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/rialo-tD6DM/fib-range-go/fib"
)

const usageText = "usage: %s [start] [--limit n]\n\nPrint n Fibonacci numbers beginning at start.\n"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	start, count, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "fib: %v\n", err)
		fmt.Fprintf(stderr, usageText, "fib")
		return 2
	}

	values, err := fib.Range(start, count)
	if err != nil {
		fmt.Fprintf(stderr, "fib: %v\n", err)
		return 2
	}

	for _, value := range values {
		fmt.Fprintln(stdout, value.String())
	}
	return 0
}

func parseArgs(args []string) (int, int, error) {
	start := 0
	count := 10
	startSet := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--limit" || arg == "-limit" || arg == "-l":
			if i+1 >= len(args) {
				return 0, 0, errors.New("missing value for --limit")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return 0, 0, fmt.Errorf("invalid limit %q", args[i])
			}
			count = n
		case strings.HasPrefix(arg, "--limit="):
			raw := strings.TrimPrefix(arg, "--limit=")
			n, err := strconv.Atoi(raw)
			if err != nil {
				return 0, 0, fmt.Errorf("invalid limit %q", raw)
			}
			count = n
		case strings.HasPrefix(arg, "-"):
			if n, err := strconv.Atoi(arg); err == nil {
				if startSet {
					return 0, 0, errors.New("only one start index is allowed")
				}
				start = n
				startSet = true
				continue
			}
			return 0, 0, fmt.Errorf("unknown flag %q", arg)
		default:
			if startSet {
				return 0, 0, errors.New("only one start index is allowed")
			}
			n, err := strconv.Atoi(arg)
			if err != nil {
				return 0, 0, fmt.Errorf("invalid start index %q", arg)
			}
			start = n
			startSet = true
		}
	}

	if start < 0 {
		return 0, 0, fib.ErrNegativeStart
	}
	if count <= 0 {
		return 0, 0, fib.ErrNonPositiveCount
	}
	return start, count, nil
}
