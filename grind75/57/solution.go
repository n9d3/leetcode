package main

import "fmt"

func uniquePaths(m int, n int) int {
	// TODO: 你自己實作
	// C(n,k) = C(n,k-1) × (n-k+1) / k

	var cal func(n, k int) int
	cal = func(n, k int) int {
		if k == 0 {
			return 1
		}
		return cal(n, k-1) * (n - k + 1) / k
	}

	return cal(m+n-2, min(m, n)-1)
}

func uniquePathsDP(m int, n int) int {
	// TODO: 你自己實作
	dp := make([][]int, m)
	for i := 0; i < len(dp); i++ {
		dp[i] = make([]int, n)
	}
	dp[0][0] = 1

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if i-1 >= 0 {
				dp[i][j] += dp[i-1][j]
			}
			if j-1 >= 0 {
				dp[i][j] += dp[i][j-1]
			}
		}
	}

	return dp[m-1][n-1]
}

func main() {
	testCases := []struct {
		desc     string
		m, n     int
		expected int
	}{
		{"一般案例", 3, 7, 28},
		{"正方形網格", 3, 3, 6},
		{"單一行", 1, 5, 1},
		{"單一列", 5, 1, 1},
		{"最小案例", 1, 1, 1},
		{"較大網格", 7, 3, 28},
	}

	for i, tc := range testCases {
		got := uniquePathsDP(tc.m, tc.n)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): m=%d, n=%d => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.m, tc.n, got, tc.expected)
	}
}
