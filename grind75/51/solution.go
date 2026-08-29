package main

import "fmt"

func canPartition(nums []int) bool {
	// TODO: 你自己實作

	var sum int
	for _, num := range nums {
		sum += num
	}
	if sum%2 != 0 {
		return false
	}
	target := sum / 2

	dp := make([]bool, target+1)
	dp[0] = true

	for i := 0; i < len(nums); i++ {
		for j := target; j >= nums[i]; j-- {
			if dp[j-nums[i]] {
				dp[j] = true
			}
		}
	}

	return dp[target]
}

func main() {
	testCases := []struct {
		desc     string
		nums     []int
		expected bool
	}{
		{"一般案例，可以平分", []int{1, 5, 11, 5}, true},
		{"無法平分", []int{1, 2, 3, 5}, false},
		{"單一元素，無法平分", []int{1}, false},
		{"全部相同元素，偶數個", []int{2, 2, 2, 2}, true},
		{"總和是奇數，一定無法平分", []int{1, 2, 4}, false},
		{"較大陣列", []int{14, 9, 8, 4, 3, 2}, true},
	}

	for i, tc := range testCases {
		got := canPartition(tc.nums)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
