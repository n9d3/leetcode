package leetcode

import (
	"testing"
)

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		nums     []int
		val      int
		wantLen  int
		wantNums []int // 不要求順序一致，只要前 n 個值正確即可
	}{
		{[]int{3, 2, 2, 3}, 3, 2, []int{2, 2}},
		{[]int{0, 1, 2, 2, 3, 0, 4, 2}, 2, 5, []int{0, 1, 3, 0, 4}},
		{[]int{}, 1, 0, []int{}},
		{[]int{1, 1, 1, 1}, 1, 0, []int{}},
		{[]int{2, 2, 3, 3}, 1, 4, []int{2, 2, 3, 3}},
	}

	for i, tt := range tests {
		numsCopy := append([]int(nil), tt.nums...) // 避免修改原始測資
		gotLen := removeElement(numsCopy, tt.val)
		if gotLen != tt.wantLen {
			t.Errorf("Test %d failed: expected length %d, got %d", i+1, tt.wantLen, gotLen)
		}
		for j := 0; j < gotLen; j++ {
			if !contains(tt.wantNums, numsCopy[j]) {
				t.Errorf("Test %d failed: unexpected element %d at index %d", i+1, numsCopy[j], j)
			}
		}
	}
}

func contains(arr []int, val int) bool {
	for _, v := range arr {
		if v == val {
			return true
		}
	}
	return false
}
