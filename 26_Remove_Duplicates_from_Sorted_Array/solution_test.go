package leetcode

import (
	"reflect"
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	tests := []struct {
		nums     []int
		wantNums []int // 預期的前 k 個元素
		wantK    int   // 預期長度
	}{
		{[]int{1, 1, 2}, []int{1, 2}, 2},
		{[]int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}, []int{0, 1, 2, 3, 4}, 5},
		{[]int{1, 1, 1, 1}, []int{1}, 1},
		{[]int{1, 2, 3, 4}, []int{1, 2, 3, 4}, 4},
	}

	for i, tt := range tests {
		numsCopy := append([]int(nil), tt.nums...) // 深拷貝以避免改動原始資料
		gotK := removeDuplicates(numsCopy)

		if gotK != tt.wantK {
			t.Errorf("Test %d failed: expected length %v, got %v", i+1, tt.wantK, gotK)
			continue
		}

		if !reflect.DeepEqual(numsCopy[:gotK], tt.wantNums) {
			t.Errorf("Test %d failed: expected nums %v, got %v", i+1, tt.wantNums, numsCopy[:gotK])
		}
	}
}
