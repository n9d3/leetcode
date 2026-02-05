package p0057

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func clone(intervals [][]int) [][]int {
	out := make([][]int, len(intervals))
	for i := range intervals {
		out[i] = []int{intervals[i][0], intervals[i][1]}
	}
	return out
}

func TestInsert(t *testing.T) {
	tests := []struct {
		name        string
		intervals   [][]int
		newInterval []int
		want        [][]int
	}{
		{
			name:        "empty intervals",
			intervals:   [][]int{},
			newInterval: []int{2, 5},
			want:        [][]int{{2, 5}},
		},
		{
			name:        "insert before all",
			intervals:   [][]int{{5, 7}, {8, 10}},
			newInterval: []int{1, 3},
			want:        [][]int{{1, 3}, {5, 7}, {8, 10}},
		},
		{
			name:        "insert after all",
			intervals:   [][]int{{1, 2}, {3, 5}},
			newInterval: []int{6, 8},
			want:        [][]int{{1, 2}, {3, 5}, {6, 8}},
		},
		{
			name:        "no overlap in middle",
			intervals:   [][]int{{1, 2}, {6, 7}},
			newInterval: []int{3, 5},
			want:        [][]int{{1, 2}, {3, 5}, {6, 7}},
		},
		{
			name:        "overlap one interval",
			intervals:   [][]int{{1, 3}, {6, 9}},
			newInterval: []int{2, 5},
			want:        [][]int{{1, 5}, {6, 9}},
		},
		{
			name:        "overlap multiple intervals",
			intervals:   [][]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}},
			newInterval: []int{4, 8},
			want:        [][]int{{1, 2}, {3, 10}},
		},
		{
			name:        "fully covered by existing",
			intervals:   [][]int{{1, 10}},
			newInterval: []int{3, 5},
			want:        [][]int{{1, 10}},
		},
		{
			name:        "touching boundaries",
			intervals:   [][]int{{1, 2}, {5, 6}},
			newInterval: []int{2, 5},
			want:        [][]int{{1, 6}},
		},
		{
			name:        "new interval covers all",
			intervals:   [][]int{{3, 4}, {6, 7}},
			newInterval: []int{1, 10},
			want:        [][]int{{1, 10}},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := insert(clone(tt.intervals), tt.newInterval)
			testutil.AssertEqual(t, got, tt.want)
		})
	}
}
