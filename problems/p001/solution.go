// Problem 1: Multiples of 3 or 5.
// https://projecteuler.net/problem=1
package p001

// Solve returns the sum of all the multiples of 3 or 5 below 1000.
func Solve() int {
	return SumOfMultiples(1000)
}

// SumOfMultiples returns the sum of the natural numbers below limit that are
// multiples of 3 or 5. Multiples of 15 are counted once for 3 and once for 5,
// so they are subtracted once.
func SumOfMultiples(limit int) int {
	return sumDivisibleBy(3, limit) + sumDivisibleBy(5, limit) - sumDivisibleBy(15, limit)
}

// sumDivisibleBy returns k + 2k + ... + nk, the sum of the multiples of k
// below limit, using the arithmetic series formula k·n(n+1)/2.
func sumDivisibleBy(k, limit int) int {
	n := (limit - 1) / k

	return k * n * (n + 1) / 2
}
