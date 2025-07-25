package leetcode

import "testing"

func TestMaxProfitIII(t *testing.T) {
	tests := []struct {
		prices []int
		want   int
	}{
		// 最基本：最多兩次交易
		{[]int{3, 3, 5, 0, 0, 3, 1, 4}, 6},        // 買0賣3 + 買1賣4
		{[]int{1, 2, 3, 4, 5}, 4},                 // 最多兩次交易，買1賣5（一次就最優）
		{[]int{7, 6, 4, 3, 1}, 0},                 // 完全下跌，不能交易
		{[]int{1, 2, 4, 2, 5, 7, 2, 4, 9, 0}, 13}, // 買1賣4 + 買2賣9

		// edge case
		{[]int{}, 0},
		{[]int{1}, 0},
		{[]int{2, 1}, 0},
		{[]int{1, 2}, 1}, // 一次交易就最優
	}

	for i, tt := range tests {
		got := maxProfit(tt.prices) // 你要實作的函式
		if got != tt.want {
			t.Errorf("Test %d failed: prices = %v, expected %d, got %d", i+1, tt.prices, tt.want, got)
		}
	}
}
