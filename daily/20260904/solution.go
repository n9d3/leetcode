package main

import "fmt"

func firstStableIndex(nums []int, k int) int {
	// TODO: 你自己實作

	preMax := nums[0]
	suffMin := make([]int, len(nums))

	for i := len(nums) - 1; i >= 0; i-- {
		if i == len(nums)-1 {
			suffMin[i] = nums[i]
		} else {
			suffMin[i] = min(suffMin[i+1], nums[i])
		}
	}

	for i := 0; i < len(nums); i++ {
		preMax = max(preMax, nums[i])
		if preMax-suffMin[i] <= k {
			return i
		}
	}

	return -1
}

func main() {
	testCases := []struct {
		desc     string
		nums     []int
		k        int
		expected int
	}{
		{"一般案例，LeetCode官方範例", []int{5, 0, 1, 4}, 3, 3},
		{"整個陣列已經很穩定，index0就符合", []int{3, 1, 1}, 2, 0},
		{"沒有任何index符合，應為-1", []int{5, 0, 1, 4}, 0, -1},
		{"單一元素，一定穩定", []int{7}, 0, 0},
		{"遞增陣列", []int{1, 2, 3, 4}, 0, 0},
	}

	for i, tc := range testCases {
		got := firstStableIndex(tc.nums, tc.k)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v, k=%d => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.nums, tc.k, got, tc.expected)
	}
}
