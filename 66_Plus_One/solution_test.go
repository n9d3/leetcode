package leetcode

import (
	"reflect"
	"testing"
)

func TestPlusOne(t *testing.T) {
	tests := []struct {
		name   string
		digits []int
		want   []int
	}{
		{
			name:   "Simple no carry",
			digits: []int{1, 2, 3},
			want:   []int{1, 2, 4},
		},
		{
			name:   "Carry single digit",
			digits: []int{1, 2, 9},
			want:   []int{1, 3, 0},
		},
		{
			name:   "Carry all digits",
			digits: []int{9, 9, 9},
			want:   []int{1, 0, 0, 0},
		},
		{
			name:   "Single digit no carry",
			digits: []int{0},
			want:   []int{1},
		},
		{
			name:   "Single digit with carry",
			digits: []int{9},
			want:   []int{1, 0},
		},
		{
			name:   "Middle carry",
			digits: []int{4, 5, 9, 9},
			want:   []int{4, 6, 0, 0},
		},
		{
			name:   "Leading zeros preserved in logic",
			digits: []int{0, 0, 9},
			want:   []int{0, 1, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := plusOne(tt.digits)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
