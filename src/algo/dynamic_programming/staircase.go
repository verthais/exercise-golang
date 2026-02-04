package main

import (
	"errors"
	"fmt"
)

func min(lhs, rhs int) int {
	if lhs < rhs {
		return lhs
	}

	return rhs
}

func ClimbStairt(cache map[int]int, step int) int {
	if step == 0 {
		return 0
	}
	if step == 1 {
		return 1
	}
	if step == 2 {
		return 2
	}

	v, ok := cache[step]
	if ok {
		return v
	}

	res := ClimbStairt(cache,step-1) + ClimbStairt(cache,step-2)
	cache[step] = res

	return res
}

func MinCostClimbing(stairs []int) int {
	a := stairs[0]
	b := stairs[1]

	for i := 2; i < len(stairs); i++ {
		c := min(a + stairs[i], b + stairs[i])
		a, b = b, c
	}

	return b
}

func HowManyPaths(step int) int {
	if step == 0 {
		return 0
	}
	if step == 1 {
		return 1
	}
	if step == 2 {
		return 2
	}

	// dp := make([]int, step+2)
	// dp[0] = 0
	// dp[1] = 1

	a := 0
	b := 1

	for i := 2; i <= step +1; i++ {
		// dp[i] = dp[i-1] + dp[i-2]
		c := a + b
		a, b = b, c
	}

	// return dp[step+1]
	return b
}

func CheapestPath(k, n int) int {
	a, b := 0, 1

	for _ = range n {
		c := a + b
		a, b = b, c
	}

	return min(a, b)
}

func randomFormat() string {
	return ""
}

// Hello returns a greeting for the named person.
func Hello(name string) (string, error) {
	// If no name was given, return an error with a message.
	if name == "" {
		return name, errors.New("empty name")
	}
	// Create a message using a random format.
	// message := fmt.Sprintf(randomFormat(), name)
	message := fmt.Sprint(randomFormat())
	return message, nil
}
