package main

import (
	"fmt"
	"reflect"
	"sort"
)

func subsets(nums []int) [][]int {
	// TODO: 你自己實作

	var result [][]int
	var path []int
	var backtracking func(index int)
	backtracking = func(index int) {
		combo := append([]int{}, path...)
		result = append(result, combo)
		for i := index; i < len(nums); i++ {
			path = append(path, nums[i])
			backtracking(i + 1)
			path = path[:len(path)-1]
		}
	}

	backtracking(0)

	return result
}

// 輔助函式：正規化結果以便比較（每個子集內排序，整體再排序）
func normalize(subs [][]int) [][]int {
	result := make([][]int, len(subs))
	for i, s := range subs {
		tmp := make([]int, len(s))
		copy(tmp, s)
		sort.Ints(tmp)
		result[i] = tmp
	}
	sort.Slice(result, func(i, j int) bool {
		if len(result[i]) != len(result[j]) {
			return len(result[i]) < len(result[j])
		}
		for k := 0; k < len(result[i]); k++ {
			if result[i][k] != result[j][k] {
				return result[i][k] < result[j][k]
			}
		}
		return false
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
			desc: "一般案例，三個元素",
			nums: []int{1, 2, 3},
			expected: [][]int{
				{}, {1}, {2}, {3}, {1, 2}, {1, 3}, {2, 3}, {1, 2, 3},
			},
		},
		{
			desc:     "單一元素",
			nums:     []int{0},
			expected: [][]int{{}, {0}},
		},
		{
			desc: "兩個元素",
			nums: []int{1, 2},
			expected: [][]int{
				{}, {1}, {2}, {1, 2},
			},
		},
	}

	for i, tc := range testCases {
		got := subsets(tc.nums)

		status := "PASS"
		if !reflect.DeepEqual(normalize(got), normalize(tc.expected)) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
