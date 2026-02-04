package p0011

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMaxArea(t *testing.T) {
	tests := []struct {
		name   string
		height []int
		want   int
	}{
		// 官方/經典
		{"example", []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49},
		{"two bars", []int{1, 1}, 1},

		// 單調序列
		{"increasing", []int{1, 2, 3, 4, 5, 6}, 9}, // (3,6) => min(3,6)*3 = 9
		{"decreasing", []int{6, 5, 4, 3, 2, 1}, 9}, // (6,3) => min(6,3)*3 = 9
		{"all equal", []int{5, 5, 5, 5, 5}, 20},    // 5*4

		// 高度為 0 / 夾零
		{"with zeros", []int{0, 2, 0, 4, 0}, 4}, // (2,4) => min(2,4)*2 = 4
		{"all zeros", []int{0, 0, 0, 0}, 0},

		// 最大值在中間 vs 兩端
		{"tall in middle", []int{1, 100, 1, 1, 1}, 4}, // (100,1) width=4 min=1 => 4
		{"tall at ends", []int{9, 1, 1, 1, 9}, 36},    // 9*4

		// 多個同高峰值，測 pointer 移動是否正確
		{"plateau peaks", []int{2, 3, 10, 10, 7, 8, 9}, 36}, // (10 at idx2, 9 at idx6) => min(10,9)*4=36

		// 重複高度、最佳解不是兩個最大高度
		{"best not two max heights", []int{4, 3, 2, 1, 4}, 16}, // 4*4
		{"classic trap", []int{1, 2, 1}, 2},                    // (2,1) width=1 min=1 => 1, but (1,1) width=2 => 2
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxArea(tt.height)
			testutil.AssertEqual(t, got, tt.want)
		})
	}
}
