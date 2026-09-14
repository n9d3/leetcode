package main

import "fmt"

func longestConsecutive(nums []int) int {
	// TODO: 你自己實作
	mp := make(map[int]bool, len(nums))
	for _, num := range nums {
		mp[num] = true
	}

	maxLength := 0
	for key := range mp {
		num := key
		curLength := 1
		if !mp[num-1] {
			for mp[num+1] {
				curLength++
				num += 1
			}
		}
		maxLength = max(maxLength, curLength)
	}

	return maxLength
}

type testCase struct {
	desc     string
	nums     []int
	expected int
}

func main() {
	tests := []testCase{
		{desc: "基本案例", nums: []int{100, 4, 200, 1, 3, 2}, expected: 4},
		{desc: "含重複元素", nums: []int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}, expected: 9},
		{desc: "空陣列", nums: []int{}, expected: 0},
		{desc: "單一元素", nums: []int{5}, expected: 1},
		{desc: "全部相同元素", nums: []int{7, 7, 7, 7}, expected: 1},
		{desc: "無連續序列", nums: []int{10, 20, 30}, expected: 1},
		{desc: "含負數", nums: []int{-1, -2, -3, 0, 1}, expected: 5},
		{desc: "兩個獨立的連續序列, 取較長者", nums: []int{1, 2, 3, 10, 11}, expected: 3},
		{desc: "順序打亂", nums: []int{9, 1, 4, 7, 3, -1, 0, 5, 8, -1, 6}, expected: 7},
		{desc: "兩個元素, 連續", nums: []int{5, 6}, expected: 2},
		{desc: "兩個元素, 不連續", nums: []int{5, 10}, expected: 1},
	}

	for i, tc := range tests {
		got := longestConsecutive(tc.nums)
		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}
		fmt.Printf("Case %d (%s) [%s] (nums=%v): got=%v, expected=%v \n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
