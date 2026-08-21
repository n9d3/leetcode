package main

import "fmt"

func maxSubArray(nums []int) int {
	// TODO: 你自己實作
	maxSum := nums[0]
	cur := 0

	for x := 0; x < len(nums); x++ {
		cur += nums[x]
		maxSum = max(maxSum, cur)
		if cur < 0 {
			cur = 0
		}
	}

	return maxSum
}

func main() {
	testCases := []struct {
		desc     string
		nums     []int
		expected int
	}{
		{"一般案例，含正負數", []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{"全部負數", []int{-3, -1, -2}, -1},
		{"全部正數", []int{1, 2, 3, 4}, 10},
		{"單一元素", []int{5}, 5},
		{"單一負數元素", []int{-1}, -1},
		{"含零與負數", []int{0, -1, 2}, 2},
	}

	for i, tc := range testCases {
		got := maxSubArray(tc.nums)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
