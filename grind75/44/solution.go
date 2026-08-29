package main

import (
	"fmt"
	"reflect"
	"sort"
)

func permute(nums []int) [][]int {
	// TODO: 你自己實作
	used := make([]bool, len(nums))

	var result [][]int
	var path []int
	var backtracking func()
	backtracking = func() {
		if len(path) == len(nums) {
			combo := append([]int{}, path...) // 找到解時複製一份存進 result
			result = append(result, combo)
			return
		}
		for i := 0; i < len(nums); i++ {
			if used[i] {
				continue
			}
			used[i] = true
			path = append(path, nums[i])

			backtracking()

			used[i] = false
			path = path[:len(path)-1]
		}
	}

	backtracking()
	return result
}

// 輔助函式：正規化結果以便比較（每個排列內容相同即可，不看順序；但排列的整體集合順序不重要）
func normalize(perms [][]int) [][]int {
	result := make([][]int, len(perms))
	copy(result, perms)
	sort.Slice(result, func(i, j int) bool {
		for k := 0; k < len(result[i]) && k < len(result[j]); k++ {
			if result[i][k] != result[j][k] {
				return result[i][k] < result[j][k]
			}
		}
		return len(result[i]) < len(result[j])
	})
	return result
}

func main() {
	testCases := []struct {
		desc     string
		nums     []int
		expected [][]int
	}{
		{
			desc:     "一般案例，三個元素",
			nums:     []int{1, 2, 3},
			expected: [][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}},
		},
		{
			desc:     "兩個元素",
			nums:     []int{0, 1},
			expected: [][]int{{0, 1}, {1, 0}},
		},
		{
			desc:     "單一元素",
			nums:     []int{1},
			expected: [][]int{{1}},
		},
	}

	for i, tc := range testCases {
		got := permute(tc.nums)

		status := "PASS"
		if !reflect.DeepEqual(normalize(got), normalize(tc.expected)) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
