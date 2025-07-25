package leetcode

import "testing"

func TestMaxProfitII(t *testing.T) {
	tests := []struct {
		prices []int
		want   int
	}{
		// 最基本：可多次交易
		{[]int{7, 1, 5, 3, 6, 4}, 7}, // 買1賣5 + 買3賣6
		{[]int{1, 2, 3, 4, 5}, 4},    // 每天買進前一天賣出
		{[]int{7, 6, 4, 3, 1}, 0},    // 全部遞減，無交易
		{[]int{2, 1, 4}, 3},          // 買1賣4

		// 其他情境測試
		{[]int{3, 2, 6, 5, 0, 3}, 7}, // 買2賣6 + 買0賣3
		{[]int{1, 2}, 1},             // 單筆利潤
		{[]int{1}, 0},                // 只有一天，不能交易
	}

	for i, tt := range tests {
		got := maxProfit(tt.prices)
		if got != tt.want {
			t.Errorf("Test %d failed: prices=%v, expected %d, got %d", i+1, tt.prices, tt.want, got)
		}
	}
}
