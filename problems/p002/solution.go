// Problem 2: Even Fibonacci Numbers.
// https://projecteuler.net/problem=2

package p002

// Solve returns the sum of the even-valued terms in the Fibonacci sequence
// whose values do not exceed four million.
func Solve() int {
	return SumEvenFibonacci(4000000)
}

// SumEvenFibonacci returns the sum of the even-valued terms in the Fibonacci
func SumEvenFibonacci(n int) int {
	a, b := 1, 2
	sum := 0

	for b <= n {
		if b%2 == 0 {
			sum += b
		}

		a, b = b, a+b
	}

	return sum
}
