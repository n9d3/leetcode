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

type testCase struct {
	desc     string
	nums     []int
	expected bool
}

func main() {
	tests := []testCase{
		{desc: "有重複", nums: []int{1, 2, 3, 1}, expected: true},
		{desc: "無重複", nums: []int{1, 2, 3, 4}, expected: false},
		{desc: "全部相同", nums: []int{1, 1, 1, 3, 3, 4, 3, 2, 4, 2}, expected: true},
		{desc: "空陣列", nums: []int{}, expected: false},
		{desc: "單一元素", nums: []int{5}, expected: false},
		{desc: "兩個相同元素", nums: []int{7, 7}, expected: true},
		{desc: "含負數與零, 無重複", nums: []int{-1, 0, 1, -2, 2}, expected: false},
		{desc: "含負數與零, 有重複", nums: []int{-1, 0, 1, -1}, expected: true},
		{desc: "重複出現在最後", nums: []int{1, 2, 3, 4, 5, 5}, expected: true},
	}

	for i, tc := range tests {
		got := containsDuplicate(tc.nums)
		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}
		fmt.Printf("Case %d (%s) [%s] (nums=%v): got=%v, expected=%v \n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
