package leetcode

import (
	"reflect"
	"testing"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name    string
		numbers []int
		target  int
		want    []int
	}{
		{
			name:    "Basic example",
			numbers: []int{2, 7, 11, 15},
			target:  9,
			want:    []int{1, 2},
		},
		{
			name:    "With negative numbers",
			numbers: []int{-3, -1, 0, 2, 4, 5},
			target:  4,
			want:    []int{2, 6},
		},
		{
			name:    "Min + Max",
			numbers: []int{1, 2, 3, 4, 5, 6},
			target:  7,
			want:    []int{1, 6},
		},
		{
			name:    "Last two match",
			numbers: []int{1, 2, 3, 4, 6},
			target:  10,
			want:    []int{4, 5},
		},
		{
			name:    "Duplicate numbers",
			numbers: []int{1, 3, 3, 4},
			target:  6,
			want:    []int{2, 3},
		},
		{
			name:    "Multiple solutions, return one",
			numbers: []int{1, 2, 3, 4, 4, 9, 56, 90},
			target:  8,
			want:    []int{4, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := twoSum(tt.numbers, tt.target)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
