# fib-range-go

Go command that prints a range of Fibonacci numbers with math/big, so values past 64-bit integers stay exact.

The positional argument is the starting index. `--limit` sets how many values to print, one decimal value per line.

Invalid flags, a negative start, or a non-positive limit exit with status 2.

Run `go run . 100 --limit 50` to print fifty values beginning at F(100).

The command uses only the Go standard library.
