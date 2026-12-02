package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

func main() {
	verbose := flag.Bool("v", false, "verbose output")
	flag.Parse()

	total := 0
	for _, p := range flag.Args() {
		n, err := countLines(p)
		if err != nil {
			if *verbose {
				fmt.Fprintln(os.Stderr, "skip", p, err)
			}
			continue
		}
		total += n
	}
	fmt.Printf("%d lines\n", total)
}
