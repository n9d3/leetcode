package main

import "fmt"

func containsDuplicate(nums []int) bool {
	// TODO: 你自己實作
	seen := make(map[int]struct{})

	for _, num := range nums {
		if _, exist := seen[num]; exist {
			return true
		}
		seen[num] = struct{}{}
	}

	return false
}

func main() {
	testCases := []struct {
		desc     string
		nums     []int
		expected bool
	}{
		{"一般案例，有重複", []int{1, 2, 3, 1}, true},
		{"一般案例，無重複", []int{1, 2, 3, 4}, false},
		{"全部相同", []int{1, 1, 1, 1}, true},
		{"單一元素", []int{1}, false},
		{"重複在最後", []int{1, 2, 3, 4, 2}, true},
		{"包含負數與零", []int{-1, 0, -1, 3}, true},
	}

	for i, tc := range testCases {
		got := containsDuplicate(tc.nums)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
