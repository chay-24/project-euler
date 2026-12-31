package p003_test

import (
	"testing"

	"github.com/chay-24/project-euler/problems/p003"
)

func TestSolve(t *testing.T) {
	if got := p003.Solve(); got != 6857 {
		t.Errorf("Solve() = %d, want 6857", got)
	}
}
