package main

import "testing"

func eval[E comparable](t *testing.T, expected E, result E) {
	if expected != result {
		t.Errorf("expected: %v got: %v", expected, result)
	}
}

func TestUniquePath(t *testing.T) {
	exp := 6
	res := UniquePath(3, 3)
	eval(t, exp, res)

	exp = 70
	res = UniquePath(5, 5)
	eval(t, exp, res)
}

func TestUniquePathWithObstacle(t *testing.T) {
	grid := [][]int{
		{0, 0, 0},
		{0, 1, 0},
		{0, 0, 0},
	}

	exp := 2
	res := UniquePathWithObstacle(grid)
	eval(t, exp, res)
}

func TestTwoSequences(t *testing.T) {
	seq1 := "tower"
	seq2 := "stone"

	exp := 3
	res := TwoSequences(seq2, seq1)
	eval(t, exp, res)
}

func TestEditDistance(t *testing.T) {
	seq1 := "horse"
	seq2 := "ros"

	exp := 3
	res := EditDistance(seq1, seq2)
	eval(t, exp, res)
}

func TestIntervalDP(t *testing.T) {
	exp := 3
	res := IntervalDP("total")
	eval(t, exp, res)

	exp = 3
	res = IntervalDP("modem")
	eval(t, exp, res)

	exp = 5
	res = IntervalDP("radar")
	eval(t, exp, res)
}

func TestNonConstTransition(t *testing.T) {
	exp := 3
	res := NonConstantTransition([]int{50, 3, 10, 7, 80})
	eval(t, exp, res)

	exp = 3
	res = NonConstantTransition([]int{3, 1, 5, 2, 4, 1})
	eval(t, exp, res)
}

func TestKnapsackLikeProblems(t *testing.T) {
	exp := true
	res := KnapsackLikeProblems([]int{3,1,5,2,4,1})
	if exp != res {
		t.Errorf("expected: %v got: %v", exp, res)
	}
}
