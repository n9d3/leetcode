package p0123

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMaxProfitIII(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{"buy0sell3 + buy1sell4", []int{3, 3, 5, 0, 0, 3, 1, 4}, 6},
		{"one trade best", []int{1, 2, 3, 4, 5}, 4},
		{"all decreasing", []int{7, 6, 4, 3, 1}, 0},
		{"two trades", []int{1, 2, 4, 2, 5, 7, 2, 4, 9, 0}, 13},
		{"empty", []int{}, 0},
		{"single", []int{1}, 0},
		{"two decreasing", []int{2, 1}, 0},
		{"two increasing", []int{1, 2}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, maxProfit(tt.prices), tt.want)
		})
	}
}
