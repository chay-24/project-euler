# Project Euler in Go

Solutions to [Project Euler](https://projecteuler.net) problems in Go

> **Spoiler warning:** the code and tests contain the answers.

## Solutions

| # | Problem | Solution |
|--:|---------|----------|
| 1 | [Multiples of 3 or 5](https://projecteuler.net/problem=1) | [p001](problems/p001/) |
| 2 | [Even Fibonacci Numbers](https://projecteuler.net/problem=2) | [p002](problems/p002/) |
| 3 | [Largest Prime Factor](https://projecteuler.net/problem=3) | [p003](problems/p003/) |

## Usage

```sh
go test ./...                # test every problem
go test -v ./problems/p001   # test one problem
go run ./euler               # print every answer
go run ./euler 2             # print the answer to problem 2
```

## Layout

```text
euler/                 prints the answers
problems/p001/
    README.md          link to the problem and how the solution works
    solution.go        Solve and the general function it calls
    solution_test.go   tests the example from the statement and the answer
```

## Adding a problem

1. Create `problems/p003` with a `README.md`, `solution.go` and
   `solution_test.go`, following `problems/p001`.
2. Add the problem to the `solutions` map in
   [euler/main.go](euler/main.go) and to the table above.
