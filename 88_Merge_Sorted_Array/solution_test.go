package leetcode

import (
	"reflect"
	"testing"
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
		{
			name:  "Basic merge",
			nums1: []int{1, 2, 3, 0, 0, 0},
			m:     3,
			nums2: []int{2, 5, 6},
			n:     3,
			want:  []int{1, 2, 2, 3, 5, 6},
		},
		{
			name:  "nums2 empty",
			nums1: []int{1},
			m:     1,
			nums2: []int{},
			n:     0,
			want:  []int{1},
		},
		{
			name:  "nums1 empty",
			nums1: []int{0},
			m:     0,
			nums2: []int{1},
			n:     1,
			want:  []int{1},
		},
		{
			name:  "nums2 smaller elements",
			nums1: []int{4, 5, 6, 0, 0, 0},
			m:     3,
			nums2: []int{1, 2, 3},
			n:     3,
			want:  []int{1, 2, 3, 4, 5, 6},
		},
		{
			name:  "all elements same",
			nums1: []int{2, 2, 3, 0, 0, 0},
			m:     3,
			nums2: []int{2, 2, 3},
			n:     3,
			want:  []int{2, 2, 2, 2, 3, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// copy to avoid modifying original
			input := make([]int, len(tt.nums1))
			copy(input, tt.nums1)

			merge(input, tt.m, tt.nums2, tt.n)
			if !reflect.DeepEqual(input, tt.want) {
				t.Errorf("merge() = %v, want %v", input, tt.want)
			}
		})
	}
}
