package main

import "fmt"

//[]int{4, 5, 6, 7, 0, 1, 2}, 0

func search(nums []int, target int) int {
	left, right := 0, len(nums)-1

	for left <= right {
		mid := left + (right-left)/2

		if nums[mid] == target {
			return mid
		}
		if nums[left] <= nums[mid] {
			if target >= nums[left] && target <= nums[mid] {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else {
			if target >= nums[mid] && target <= nums[right] {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}

	return -1
}

func main() {
	testCases := []struct {
		desc     string
		nums     []int
		target   int
		expected int
	}{
		{"一般案例，target在右半部", []int{4, 5, 6, 7, 0, 1, 2}, 0, 4},
		{"一般案例，target在左半部", []int{4, 5, 6, 7, 0, 1, 2}, 5, 1},
		{"target不存在", []int{4, 5, 6, 7, 0, 1, 2}, 3, -1},
		{"單一元素，找得到", []int{1}, 0, -1},
		{"單一元素，找不到", []int{1}, 1, 0},
		{"沒有旋轉，正常排序", []int{1, 2, 3, 4, 5}, 3, 2},
		{"旋轉點在最前面", []int{5, 1, 2, 3, 4}, 1, 1},
	}

	for i, tc := range testCases {
		got := search(tc.nums, tc.target)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v, target=%d => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.nums, tc.target, got, tc.expected)
	}
}
