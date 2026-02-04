package testutil

import "sort"

func Sort2D(nums [][]int) {
	sort.Slice(nums, func(i, j int) bool {
		for k := range nums[i] {
			if nums[i][k] != nums[j][k] {
				return nums[i][k] < nums[j][k]
			}
		}
		return false
	})
}

func EqualIgnoreOrder(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[int]int{}
	for _, v := range a {
		m[v]++
	}
	for _, v := range b {
		m[v]--
		if m[v] < 0 {
			return false
		}
	}
	return true
}
