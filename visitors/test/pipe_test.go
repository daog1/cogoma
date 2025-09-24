package visitors_test

import (
	"testing"

	"github.com/daog1/cogoma/visitors"
)

func TestPipe(t *testing.T) {
	// Test Pipe1
	result1 := visitors.Pipe1(5, func(x int) int { return x * 2 })
	if result1 != 10 {
		t.Errorf("Pipe1 failed, expected 10, got %d", result1)
	}

	// Test Pipe2
	result2 := visitors.Pipe2(5, func(x int) int { return x * 2 }, func(x int) int { return x + 1 })
	if result2 != 11 {
		t.Errorf("Pipe2 failed, expected 11, got %d", result2)
	}

	// Test Pipe3
	result3 := visitors.Pipe3(5, func(x int) int { return x * 2 }, func(x int) int { return x + 1 }, func(x int) int { return x * 3 })
	if result3 != 33 {
		t.Errorf("Pipe3 failed, expected 33, got %d", result3)
	}

	// Test Pipe4
	result4 := visitors.Pipe4(5, func(x int) int { return x * 2 }, func(x int) int { return x + 1 }, func(x int) int { return x * 3 }, func(x int) int { return x - 2 })
	if result4 != 31 {
		t.Errorf("Pipe4 failed, expected 31, got %d", result4)
	}

	// Test Pipe5
	result5 := visitors.Pipe5(5, func(x int) int { return x * 2 }, func(x int) int { return x + 1 }, func(x int) int { return x * 3 }, func(x int) int { return x - 2 }, func(x int) int { return x + 10 })
	if result5 != 41 {
		t.Errorf("Pipe5 failed, expected 41, got %d", result5)
	}
}