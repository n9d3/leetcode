package leetcode

import "testing"

func TestContainsDuplicate(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want bool
	}{
		{
			name: "No Duplicates Small Array",
			nums: []int{1, 2, 3, 4},
			k:    2,
			want: false,
		},
		{
			name: "Has Duplicates Within K",
			nums: []int{1, 2, 3, 1},
			k:    3,
			want: true,
		},
		{
			name: "Has Duplicates But Too Far",
			nums: []int{1, 2, 3, 1, 2, 3},
			k:    1,
			want: false,
		},
		{
			name: "All Elements Same And K Large",
			nums: []int{5, 5, 5, 5},
			k:    1,
			want: true,
		},
		{
			name: "Single Element Array",
			nums: []int{42},
			k:    5,
			want: false,
		},
		{
			name: "Duplicates At Exact K Distance",
			nums: []int{1, 0, 1, 1},
			k:    1,
			want: true,
		},
		{
			name: "Large Array No Duplicates",
			nums: []int{10, 20, 30, 40, 50, 60},
			k:    2,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsNearbyDuplicate(tt.nums, tt.k)
			if got != tt.want {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
