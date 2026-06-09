package p0167

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name    string
		numbers []int
		target  int
		want    []int
	}{
		{"basic", []int{2, 7, 11, 15}, 9, []int{1, 2}},
		{"negative numbers", []int{-3, -1, 0, 2, 4, 5}, 4, []int{2, 6}},
		{"min + max", []int{1, 2, 3, 4, 5, 6}, 7, []int{1, 6}},
		{"last two match", []int{1, 2, 3, 4, 6}, 10, []int{4, 5}},
		{"duplicates", []int{1, 3, 3, 4}, 6, []int{2, 3}},
		{"multiple solutions", []int{1, 2, 3, 4, 4, 9, 56, 90}, 8, []int{4, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, twoSum(tt.numbers, tt.target), tt.want)
		})
	}
}
