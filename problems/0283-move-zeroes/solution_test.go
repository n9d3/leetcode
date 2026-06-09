package p0283

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMoveZeroes(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{"mixed zeros", []int{0, 1, 0, 3, 12}, []int{1, 3, 12, 0, 0}},
		{"all zeros", []int{0, 0, 0}, []int{0, 0, 0}},
		{"no zeros", []int{1, 2, 3}, []int{1, 2, 3}},
		{"zeros at front", []int{0, 0, 1}, []int{1, 0, 0}},
		{"zeros at end", []int{1, 2, 3, 0, 0}, []int{1, 2, 3, 0, 0}},
		{"mixed with negatives", []int{-1, 0, 2, 0, -3}, []int{-1, 2, -3, 0, 0}},
		{"single zero", []int{0}, []int{0}},
		{"single non-zero", []int{5}, []int{5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.nums))
			copy(input, tt.nums)
			moveZeroes(input)
			testutil.AssertEqual(t, input, tt.want)
		})
	}
}
