package p0349

import (
	"sort"
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestIntersection(t *testing.T) {
	tests := []struct {
		name  string
		nums1 []int
		nums2 []int
		want  []int
	}{
		{"basic intersection", []int{1, 2, 2, 1}, []int{2, 2}, []int{2}},
		{"no intersection", []int{1, 3, 5}, []int{2, 4, 6}, []int{}},
		{"identical arrays", []int{1, 2, 3}, []int{1, 2, 3}, []int{1, 2, 3}},
		{"duplicates in arrays", []int{4, 9, 5, 4}, []int{9, 4, 9, 8, 4}, []int{4, 9}},
		{"one empty", []int{}, []int{1, 2, 3}, []int{}},
		{"both empty", []int{}, []int{}, []int{}},
		{"large numbers", []int{1000000, 500000, 1}, []int{500000, 2}, []int{500000}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := intersection(tt.nums1, tt.nums2)
			sort.Ints(got)
			sort.Ints(tt.want)
			testutil.AssertEqual(t, got, tt.want)
		})
	}
}
