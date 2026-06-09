package p0121

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMaxProfit(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{"buy 1 sell 6", []int{7, 1, 5, 3, 6, 4}, 5},
		{"no trade", []int{7, 6, 4, 3, 1}, 0},
		{"buy 1 sell 5", []int{1, 2, 3, 4, 5}, 4},
		{"buy 2 sell 4", []int{2, 4, 1}, 2},
		{"buy 0 sell 4", []int{3, 3, 5, 0, 0, 3, 1, 4}, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, maxProfit(tt.prices), tt.want)
		})
	}
}
