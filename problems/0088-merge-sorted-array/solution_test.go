package p0088

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name  string
		nums1 []int
		m     int
		nums2 []int
		n     int
		want  []int
	}{
		{"basic merge", []int{1, 2, 3, 0, 0, 0}, 3, []int{2, 5, 6}, 3, []int{1, 2, 2, 3, 5, 6}},
		{"nums2 empty", []int{1}, 1, []int{}, 0, []int{1}},
		{"nums1 empty", []int{0}, 0, []int{1}, 1, []int{1}},
		{"nums2 smaller", []int{4, 5, 6, 0, 0, 0}, 3, []int{1, 2, 3}, 3, []int{1, 2, 3, 4, 5, 6}},
		{"all same", []int{2, 2, 3, 0, 0, 0}, 3, []int{2, 2, 3}, 3, []int{2, 2, 2, 2, 3, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.nums1))
			copy(input, tt.nums1)
			merge(input, tt.m, tt.nums2, tt.n)
			testutil.AssertEqual(t, input, tt.want)
		})
	}
}
