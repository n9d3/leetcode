package leetcode

import "testing"

func TestMaxProfit(t *testing.T) {
	tests := []struct {
		prices []int
		want   int
	}{
		{[]int{7, 1, 5, 3, 6, 4}, 5},       // 買 1 賣 6
		{[]int{7, 6, 4, 3, 1}, 0},          // 無交易
		{[]int{1, 2, 3, 4, 5}, 4},          // 買 1 賣 5
		{[]int{2, 4, 1}, 2},                // 買 2 賣 4
		{[]int{3, 3, 5, 0, 0, 3, 1, 4}, 4}, // 買 0 賣 4
	}

	for i, tt := range tests {
		got := maxProfit(tt.prices)
		if got != tt.want {
			t.Errorf("Test %d failed: expected %d, got %d", i+1, tt.want, got)
		}
	}
}
