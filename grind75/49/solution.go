package main

import (
	"fmt"
	"reflect"
)

func sortColors(nums []int) {
	// TODO: 你自己實作（原地排序，不回傳值）
	low, mid, high := 0, 0, len(nums)-1

	for mid <= high {
		if nums[mid] == 0 {
			nums[mid], nums[low] = nums[low], nums[mid]
			mid++
			low++
		} else if nums[mid] == 1 {
			mid++
		} else {
			nums[mid], nums[high] = nums[high], nums[mid]
			high--
		}
	}
}

func main() {
	testCases := []struct {
		desc     string
		nums     []int
		expected []int
	}{
		{"一般案例", []int{2, 0, 2, 1, 1, 0}, []int{0, 0, 1, 1, 2, 2}},
		{"已經排序好", []int{0, 1, 2}, []int{0, 1, 2}},
		{"全部相同", []int{1, 1, 1}, []int{1, 1, 1}},
		{"單一元素", []int{0}, []int{0}},
		{"逆序排列", []int{2, 1, 0}, []int{0, 1, 2}},
		{"只有兩種顏色", []int{2, 0, 2, 0}, []int{0, 0, 2, 2}},
	}

	for i, tc := range testCases {
		numsCopy := append([]int{}, tc.nums...)
		sortColors(numsCopy)

		status := "PASS"
		if !reflect.DeepEqual(numsCopy, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.nums, numsCopy, tc.expected)
	}
}
