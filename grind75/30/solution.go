package main

import (
	"fmt"
	"reflect"
	"sort"
)

func threeSum(nums []int) [][]int {
	// TODO: 你自己實作
	result := make([][]int, 0)

	sort.Slice(nums, func(i, j int) bool {
		return nums[i] < nums[j]
	})

	for x := 0; x < len(nums); x++ {
		if x > 0 && nums[x] == nums[x-1] {
			continue
		}
		left, right := x+1, len(nums)-1
		for left < right {
			if nums[left]+nums[right]+nums[x] > 0 {
				right--
			} else if nums[left]+nums[right]+nums[x] < 0 {
				left++
			} else {
				result = append(result, []int{nums[x], nums[left], nums[right]})
				left++
				right--
				for left < right && nums[left] == nums[left-1] {
					left++
				}
				for left < right && nums[right] == nums[right+1] {
					right--
				}
			}
		}
	}

	return result
}

// 輔助函式：因為答案順序不要求固定，比較前先正規化（每個三元組內排序 + 整體排序）
func normalize(triplets [][]int) [][]int {
	result := make([][]int, len(triplets))
	for i, t := range triplets {
		tmp := make([]int, len(t))
		copy(tmp, t)
		sort.Ints(tmp)
		result[i] = tmp
	}
	sort.Slice(result, func(i, j int) bool {
		for k := 0; k < len(result[i]) && k < len(result[j]); k++ {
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
			desc:     "一般案例，多組解",
			nums:     []int{-1, 0, 1, 2, -1, -4},
			expected: [][]int{{-1, -1, 2}, {-1, 0, 1}},
		},
		{
			desc:     "全部為零",
			nums:     []int{0, 0, 0},
			expected: [][]int{{0, 0, 0}},
		},
		{
			desc:     "沒有解",
			nums:     []int{0, 1, 1},
			expected: [][]int{},
		},
		{
			desc:     "元素不足三個",
			nums:     []int{1, 2},
			expected: [][]int{},
		},
		{
			desc:     "含大量重複，需去重",
			nums:     []int{-2, 0, 0, 2, 2},
			expected: [][]int{{-2, 0, 2}},
		},
	}

	for i, tc := range testCases {
		got := threeSum(tc.nums)

		status := "PASS"
		if !reflect.DeepEqual(normalize(got), normalize(tc.expected)) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
