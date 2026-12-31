// problem 3: Largest prime factor.
// https://projecteuler.net/problem=3

package p003

func Solve() int {
	n := 600851475143
	largest := 0

	for i := 2; i*i <= n; i++ {
		for n%i == 0 {
			largest = i
			n /= i
		}
	}

	if n > 1 {
		largest = n
	}

	return largest
}
