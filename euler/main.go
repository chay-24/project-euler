// Euler prints the answers to the solved Project Euler problems.
package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/chay-24/project-euler/problems/p001"
	"github.com/chay-24/project-euler/problems/p002"
	"github.com/chay-24/project-euler/problems/p003"
)

// solutions maps each problem number to the function that solves it.
var solutions = map[int]func() int{
	1: p001.Solve,
	2: p002.Solve,
	3: p003.Solve,
}

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: euler [problem ...]")
	}
	flag.Parse()

	problems := slices.Sorted(maps.Keys(solutions))
	if flag.NArg() > 0 {
		problems = nil
		for _, arg := range flag.Args() {
			n, err := strconv.Atoi(arg)
			if err != nil || solutions[n] == nil {
				fmt.Fprintf(os.Stderr, "euler: no solution for problem %q\n", arg)
				os.Exit(1)
			}

			problems = append(problems, n)
		}
	}

	for _, n := range problems {
		start := time.Now()
		answer := solutions[n]()
		fmt.Printf("Problem %d: %d (%v)\n", n, answer, time.Since(start))
	}
}
