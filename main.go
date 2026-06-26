package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const defaultLength = 20

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(stderr)

	length := fs.Int("length", defaultLength, "password length")
	seed := fs.Int64("seed", 0, "deterministic seed")
	charset := fs.String("charset", DefaultCharset, "characters to draw from")

	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: pwgen --length %d --seed 3\n", defaultLength)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(stderr, "unexpected positional arguments")
		return 2
	}

	password, err := Generate(*length, *seed, *charset)
	if err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, password)
	return 0
}
