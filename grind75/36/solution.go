package main

import "fmt"

func coinChange(coins []int, amount int) int {
	// TODO: 你自己實作

	// 湊出 i-coin
	dp := make([]int, amount+1)
	for i := range dp {
		dp[i] = amount + 1
	}
	dp[0] = 0

	for i := 1; i <= amount; i++ {
		for _, coin := range coins {
			if coin <= i {
				dp[i] = min(dp[i], dp[i-coin]+1)
			}
		}
	}

	if dp[amount] == amount+1 {
		return -1
	}
	return dp[amount]
}

func main() {
	testCases := []struct {
		desc     string
		coins    []int
		amount   int
		expected int
	}{
		{"一般案例", []int{1, 2, 5}, 11, 3},
		{"無解，湊不出來", []int{2}, 3, -1},
		{"amount 是 0", []int{1}, 0, 0},
		{"單一硬幣剛好整除", []int{1}, 2, 2},
		{"需要用到較大面額才是最優解", []int{1, 4, 5}, 8, 2},
		{"多種硬幣，較大金額", []int{1, 2, 5}, 100, 20},
	}

	for i, tc := range testCases {
		got := coinChange(tc.coins, tc.amount)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): coins=%v, amount=%d => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.coins, tc.amount, got, tc.expected)
	}
}
