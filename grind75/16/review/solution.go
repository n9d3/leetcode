package main

import "fmt"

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

func main() {
	testCases := []struct {
		desc     string
		n        int
		expected int
	}{
		{"最小案例n=1", 1, 1},
		{"n=2", 2, 2},
		{"一般案例", 3, 3},
		{"稍大案例", 4, 5},
		{"驗證費氏數列規律", 5, 8},
	}

	for i, tc := range testCases {
		got := climbStairs(tc.n)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): n=%d => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.n, got, tc.expected)
	}
}
