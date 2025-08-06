package leetcode

import (
	"reflect"
	"testing"
)

func TestMajorityElement(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{
			name: "Single Element",
			nums: []int{1},
			want: 1,
		},
		{
			name: "All Same Elements",
			nums: []int{2, 2, 2, 2, 2},
			want: 2,
		},
		{
			name: "Majority At Start",
			nums: []int{3, 3, 3, 1, 2},
			want: 3,
		},
		{
			name: "Majority At End",
			nums: []int{1, 2, 3, 3, 3},
			want: 3,
		},
		{
			name: "Mixed Elements",
			nums: []int{2, 2, 1, 1, 1, 2, 2},
			want: 2,
		},
		{
			name: "Negative Numbers",
			nums: []int{-1, -1, -1, 2, 3},
			want: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := majorityElement(tt.nums)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
