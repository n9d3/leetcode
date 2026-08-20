package _6

func climbStairs(n int) int {
	if n < 3 {
		return n
	}

	prev1, prev2 := 1, 2

	for x := 2; x < n; x++ {
		prev1, prev2 = prev2, prev1+prev2
	}

	return prev2
}
