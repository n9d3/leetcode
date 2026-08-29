package main

import "fmt"

func maxProfit(prices []int) int {
	if len(prices) == 0 {
		return 0
	}
	minPrice := prices[0]
	maxProf := 0

	for x := 1; x < len(prices); x++ {
		if prices[x] < minPrice {
			minPrice = prices[x]
			continue
		}
		profit := prices[x] - minPrice
		if profit > maxProf {
			maxProf = profit
		}
	}

	return maxProf
}

type testCase struct {
	prices   []int
	expected int
}

func main() {
	testCases := []testCase{
		{
			prices:   []int{7, 1, 5, 3, 6, 4},
			expected: 5, // 在價格1買，價格6賣
		},
		{
			prices:   []int{7, 6, 4, 3, 1},
			expected: 0, // 一路下跌，無法獲利
		},
		{
			prices:   []int{1},
			expected: 0, // 只有一天，無法交易
		},
		{
			prices:   []int{2, 4, 1},
			expected: 2, // 在2買，在4賣
		},
		{
			prices:   []int{1, 2},
			expected: 1, // 最簡單的上漲情況
		},
		{
			prices:   []int{3, 3, 3, 3},
			expected: 0, // 價格完全不變
		},
		{
			prices:   []int{2, 1, 2, 1, 0, 1, 2},
			expected: 2, // 多次波動，最大差值在後段
		},
		{
			prices:   []int{1, 2, 3, 4, 5},
			expected: 4, // 一路上漲，最低點買最高點賣
		},
	}

	for i, tc := range testCases {
		got := maxProfitReview(tc.prices)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s]: prices=%v => got=%d, expected=%d\n",
			i+1, status, tc.prices, got, tc.expected)
	}
}
