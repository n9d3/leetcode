package p0056

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

// 因為 merge 會 sort in-place，避免污染測資
func clone(intervals [][]int) [][]int {
	out := make([][]int, len(intervals))
	for i := range intervals {
		out[i] = []int{intervals[i][0], intervals[i][1]}
	}
	return out
}

func TestMerge(t *testing.T) {
	tests := []struct {
		name      string
		intervals [][]int
		want      [][]int
	}{
		{
			name:      "empty",
			intervals: [][]int{},
			want:      nil,
		},
		{
			name:      "single interval",
			intervals: [][]int{{1, 3}},
			want:      [][]int{{1, 3}},
		},
		{
			name:      "already merged",
			intervals: [][]int{{1, 4}, {5, 6}},
			want:      [][]int{{1, 4}, {5, 6}},
		},
		{
			name:      "simple overlap",
			intervals: [][]int{{1, 3}, {2, 6}},
			want:      [][]int{{1, 6}},
		},
		{
			name:      "chain overlap",
			intervals: [][]int{{1, 3}, {2, 4}, {3, 5}},
			want:      [][]int{{1, 5}},
		},
		{
			name:      "unsorted input",
			intervals: [][]int{{8, 10}, {1, 3}, {2, 6}},
			want:      [][]int{{1, 6}, {8, 10}},
		},
		{
			name:      "contained interval",
			intervals: [][]int{{1, 10}, {2, 3}, {4, 8}},
			want:      [][]int{{1, 10}},
		},
		{
			name:      "touching boundary",
			intervals: [][]int{{1, 4}, {4, 5}},
			want:      [][]int{{1, 5}},
		},
		{
			name:      "same start",
			intervals: [][]int{{1, 4}, {1, 5}},
			want:      [][]int{{1, 5}},
		},
		{
			name:      "same end",
			intervals: [][]int{{1, 5}, {2, 5}},
			want:      [][]int{{1, 5}},
		},
		{
			name:      "multiple groups",
			intervals: [][]int{{1, 3}, {2, 4}, {6, 8}, {7, 9}},
			want:      [][]int{{1, 4}, {6, 9}},
		},
		{
			name:      "single point intervals",
			intervals: [][]int{{1, 1}, {1, 1}, {2, 2}},
			want:      [][]int{{1, 1}, {2, 2}},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := merge(clone(tt.intervals))
			testutil.AssertEqual(t, got, tt.want)
		})
	}
}
