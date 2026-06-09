package p0122

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMaxProfitII(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{"buy1sell5 + buy3sell6", []int{7, 1, 5, 3, 6, 4}, 7},
		{"every day profit", []int{1, 2, 3, 4, 5}, 4},
		{"all decreasing", []int{7, 6, 4, 3, 1}, 0},
		{"buy1sell4", []int{2, 1, 4}, 3},
		{"buy2sell6 + buy0sell3", []int{3, 2, 6, 5, 0, 3}, 7},
		{"single profit", []int{1, 2}, 1},
		{"one day", []int{1}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, maxProfit(tt.prices), tt.want)
		})
	}
}
