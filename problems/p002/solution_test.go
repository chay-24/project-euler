package p002_test

import (
	"testing"

	"github.com/chay-24/project-euler/problems/p002"
)

func TestSumEvenFibonacci(t *testing.T) {
	if got := p002.SumEvenFibonacci(10); got != 10 {
		t.Errorf("SumEvenFibonacci(10) = %d, want 10", got)
	}
}
