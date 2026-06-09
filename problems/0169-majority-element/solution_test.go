package p0169

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMajorityElement(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"single element", []int{1}, 1},
		{"all same", []int{2, 2, 2, 2, 2}, 2},
		{"majority at start", []int{3, 3, 3, 1, 2}, 3},
		{"majority at end", []int{1, 2, 3, 3, 3}, 3},
		{"mixed elements", []int{2, 2, 1, 1, 1, 2, 2}, 2},
		{"negative numbers", []int{-1, -1, -1, 2, 3}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, majorityElement(tt.nums), tt.want)
		})
	}
}
