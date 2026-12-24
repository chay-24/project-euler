package p001

import "testing"

func TestSumOfMultiples(t *testing.T) {
	// Example from the problem statement: 3 + 5 + 6 + 9 = 23.
	if got := SumOfMultiples(10); got != 23 {
		t.Errorf("SumOfMultiples(10) = %d, want 23", got)
	}
}

func TestSolve(t *testing.T) {
	if got := Solve(); got != 233168 {
		t.Errorf("Solve() = %d, want 233168", got)
	}
}
