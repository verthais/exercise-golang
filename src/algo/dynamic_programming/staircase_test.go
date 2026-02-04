package main

import (
	"testing"
)

func TestMin(t *testing.T) {
	dataset := []struct {
		Expected int
		A        int
		B        int
	}{
		{1, 1, 3},
		{1, 3, 1},
	}

	for _, data := range dataset {
		res := min(data.A, data.B)
		if data.Expected != res {
			t.Errorf("expected: %d got: %d", data.Expected, res)
		}
	}
}

func TestClimbStairs(t *testing.T) {
	counts := map[int]int{}

	res := ClimbStairt(counts, 0)
	if res != 0 {
		t.Errorf("expected: %d got: %d", 0, res)
	}
	res = ClimbStairt(counts, 1)
	if res != 1 {
		t.Errorf("expected: %d got: %d", 1, res)
	}
	res = ClimbStairt(counts, 2)
	if res != 2 {
		t.Errorf("expected: %d got: %d", 2, res)
	}
	res = ClimbStairt(counts, 3)
	if res != 3 {
		t.Errorf("expected: %d got: %d", 3, res)
	}
	res = ClimbStairt(counts, 4)
	if res != 5 {
		t.Errorf("expected: %d got: %d", 5, res)
	}
	res = ClimbStairt(counts, 5)
	if res != 8 {
		t.Errorf("expected: %d got: %d", 8, res)
	}
	res = ClimbStairt(counts, 50)
	if res != 20365011074 {
		t.Errorf("expected: %d got: %d", 20365011074, res)
	}
}

func TestMinCostClimbing(t *testing.T) {
	data := []int{5, 18, 4, 15,6}
	expected := 15
 
	res := MinCostClimbing(data)
	if res != expected {
		t.Errorf("expected: %d got: %d", expected, res)
	}
}

func TestHowManyPaths(t *testing.T) {

	res := HowManyPaths(0)
	if res != 0 {
		t.Errorf("expected: %d got: %d", 0, res)
	}

	res = HowManyPaths(1)
	if res != 1 {
		t.Errorf("expected: %d got: %d", 1, res)
	}

	res = HowManyPaths(2)
	if res != 2 {
		t.Errorf("expected: %d got: %d", 2, res)
	}

	res = HowManyPaths(3)
	if res != 3 {
		t.Errorf("expected: %d got: %d", 3, res)
	}

	res = HowManyPaths(4)
	if res != 5 {
		t.Errorf("expected: %d got: %d", 5, res)
	}
}

func TestCheapestPath(t *testing.T) {

	res := CheapestPath(0, 0)
	if res != 0 {
		t.Errorf("expected: %d got: %d", 0, res)
	}

	res = CheapestPath(0, 1)
	if res != 1 {
		t.Errorf("expected: %d got: %d", 0, res)
	}

	res = CheapestPath(0, 2)
	if res != 1 {
		t.Errorf("expected: %d got: %d", 0, res)
	}

	res = CheapestPath(0, 3)
	if res != 2 {
		t.Errorf("expected: %d got: %d", 0, res)
	}

	res = CheapestPath(0, 4)
	if res != 2 {
		t.Errorf("expected: %d got: %d", 0, res)
	}

	res = CheapestPath(0, 5)
	if res != 3 {
		t.Errorf("expected: %d got: %d", 0, res)
	}
}
