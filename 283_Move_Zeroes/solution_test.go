package leetcode

import (
	"reflect"
	"testing"
)

func TestMoveZeroes(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "基本範例：混合零與非零",
			nums: []int{0, 1, 0, 3, 12},
			want: []int{1, 3, 12, 0, 0},
		},
		{
			name: "全部為零",
			nums: []int{0, 0, 0},
			want: []int{0, 0, 0},
		},
		{
			name: "完全沒有零",
			nums: []int{1, 2, 3},
			want: []int{1, 2, 3},
		},
		{
			name: "零在開頭",
			nums: []int{0, 0, 1},
			want: []int{1, 0, 0},
		},
		{
			name: "零在結尾",
			nums: []int{1, 2, 3, 0, 0},
			want: []int{1, 2, 3, 0, 0},
		},
		{
			name: "包含正數、負數與零",
			nums: []int{-1, 0, 2, 0, -3},
			want: []int{-1, 2, -3, 0, 0},
		},
		{
			name: "單一元素為零",
			nums: []int{0},
			want: []int{0},
		},
		{
			name: "單一元素為非零",
			nums: []int{5},
			want: []int{5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.nums))
			copy(input, tt.nums)

			moveZeroes(input)

			if !reflect.DeepEqual(input, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, input)
			}
		})
	}
}
