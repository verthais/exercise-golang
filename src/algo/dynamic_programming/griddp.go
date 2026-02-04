package main

func UniquePath(x, y int) int {
	grid := make([][]int, y)

	for i := range y {
		grid[i] = make([]int, x)
	}

	for i := 0; i < x; i++ {
		grid[0][i] = 1
	}

	for i := 0; i < y; i++ {
		grid[i][0] = 1
	}

	for i := 1; i < y; i++ {
		for j := 1; j < x; j++ {
			grid[i][j] = grid[i-1][j] + grid[i][j-1]
		}
	}

	return grid[y-1][x-1]
}

func TwoSequences(lhs, rhs string) int {
	Y := len(lhs) + 1
	X := len(rhs) + 1

	Yr := []rune(lhs)
	Xr := []rune(rhs)

	dp := make([][]int, Y)

	for i := 0; i < Y; i++ {
		dp[i] = make([]int, X)
	}

	for y := 0; y < Y; y++ {
		dp[y][0] = 0
	}

	for x := 0; x < X; x++ {
		dp[0][x] = 0
	}

	for y := 1; y < Y; y++ {
		for x := 1; x < X; x++ {

			if Yr[y-1] == Xr[x-1] {
				dp[y][x] = dp[y-1][x-1] + 1
			} else {
				dp[y][x] = max(dp[y][x-1], dp[y-1][x])
			}
		}
	}

	return dp[Y-1][X-1]
}

func EditDistance(lhs, rhs string) int {
	Y := len(lhs) + 1
	X := len(rhs) + 1

	Yr := []rune(lhs)
	Xr := []rune(rhs)

	dp := make([][]int, Y)

	for i := 0; i < Y; i++ {
		dp[i] = make([]int, X)
	}

	for y := 0; y < Y; y++ {
		dp[y][0] = y
	}

	for x := 0; x < X; x++ {
		dp[0][x] = x
	}

	for y := 1; y < Y; y++ {
		for x := 1; x < X; x++ {
			if Yr[y-1] == Xr[x-1] {
				dp[y][x] = dp[y-1][x-1]
			} else {
				dp[y][x] = min(dp[y][x-1], dp[y-1][x])
			}
		}
	}

	return dp[Y-1][X-1]
}

func IntervalDP(seq string) int {
	N := len(seq)
	dp := make([][]int, N)

	for i := range N {
		dp[i] = make([]int, N)
	}

	for x := range N {
		dp[x][x] = 1
	}

	for y := 2; y <= N; y++ {
		for x := 0; x <= N-y; x++ {
			j := x + y - 1

			if seq[x] == seq[j] {
				dp[x][j] = dp[x+1][j-1] + 2
			} else {
				dp[x][j] = max(dp[x+1][j], dp[x][j-1])
			}
		}
	}

	return dp[0][N-1]
}

func NonConstantTransition(nums []int) int {
	N := len(nums)
	dp := make([]int, N)
	res := 0

	for i := 0; i < N; i++ {
		dp[i] = 1
	}

	for i := 1; i < N; i++ {
		for j := 1; j < i; j++ {
			if nums[j] < nums[i] {
				dp[i] = max(dp[i], dp[j]+1)
				res = max(res, dp[i])
			}
		}
	}

	return res
}

func KnapsackLikeProblems(nums []int) bool {
	sum := 0
	for i := range nums {
		sum += nums[i]
	}

	if sum%2 != 0 {
		return false
	}

	sum = sum / 2

	dp := make([]bool, sum)
	dp[0] = true

	for i := range nums {
		num := nums[i]
		for s := sum - num - 1; s >= 0; s-- {
			if dp[s] {
				dp[s+num] = true
			}
		}
	}

	return dp[sum - 1]
}

func UniquePathWithObstacle(grid [][]int) int {
	Y := len(grid)
	X := len(grid[0])

	dp := make([][]int, Y)
	for i := 0; i < Y; i++ {
		dp[i] = make([]int, X)
	}

	for i := 0; i < Y; i++ {
		if grid[i][0] == 1 {
			break
		}

		dp[i][0] = 1
	}

	for i := 0; i < X; i++ {
		if grid[0][i] == 1 {
			break
		}

		dp[0][i] = 1
	}

	for i := 1; i < Y; i++ {
		for j := 1; j < X; j++ {
			if grid[i][j] == 1 {
				dp[i][j] = 0
			} else {
				dp[i][j] = dp[i-1][j] + dp[i][j-1]
			}
		}
	}

	return dp[Y-1][X-1]
}
