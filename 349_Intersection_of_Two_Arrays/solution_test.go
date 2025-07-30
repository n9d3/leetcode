package leetcode

import (
	"reflect"
	"sort"
	"testing"
)

func TestIntersection(t *testing.T) {
	tests := []struct {
		name  string
		nums1 []int
		nums2 []int
		want  []int
	}{
		// 基本測資
		{"Basic intersection", []int{1, 2, 2, 1}, []int{2, 2}, []int{2}},

		// 沒有交集
		{"No intersection", []int{1, 3, 5}, []int{2, 4, 6}, []int{}},

		// 完全相同
		{"Identical arrays", []int{1, 2, 3}, []int{1, 2, 3}, []int{1, 2, 3}},

		// 包含重複元素但交集唯一
		{"Duplicates in arrays", []int{4, 9, 5, 4}, []int{9, 4, 9, 8, 4}, []int{4, 9}},

		// 單邊為空
		{"One empty array", []int{}, []int{1, 2, 3}, []int{}},

		// 兩邊都空
		{"Both empty arrays", []int{}, []int{}, []int{}},

		// 大數字測試
		{"Large numbers", []int{1000000, 500000, 1}, []int{500000, 2}, []int{500000}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := intersection(tt.nums1, tt.nums2)

			// 對結果與期望值排序，避免順序影響比較
			sort.Ints(got)
			sort.Ints(tt.want)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
