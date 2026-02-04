package p0026

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestRemoveDuplicates(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		wantNums []int
		wantK    int
	}{
		{
			name:     "basic",
			nums:     []int{1, 1, 2},
			wantNums: []int{1, 2},
			wantK:    2,
		},
		{
			name:     "multiple duplicates",
			nums:     []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4},
			wantNums: []int{0, 1, 2, 3, 4},
			wantK:    5,
		},
		{
			name:     "all same",
			nums:     []int{1, 1, 1, 1},
			wantNums: []int{1},
			wantK:    1,
		},
		{
			name:     "already unique",
			nums:     []int{1, 2, 3, 4},
			wantNums: []int{1, 2, 3, 4},
			wantK:    4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			numsCopy := append([]int(nil), tt.nums...) // 深拷貝避免影響原資料

			gotK := removeDuplicates(numsCopy)

			testutil.AssertEqual(t, gotK, tt.wantK)
			testutil.AssertEqual(t, numsCopy[:gotK], tt.wantNums)
		})
	}
}
