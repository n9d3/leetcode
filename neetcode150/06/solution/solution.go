package main

import "fmt"

func twoSum(nums []int, target int) []int {
	// TODO: 你自己實作
	mp := make(map[int]int)

	for i, num := range nums {
		if v, exist := mp[target-num]; exist {
			return []int{i, v}
		}
		mp[num] = i
	}

	return nil
}

type testCase struct {
	desc     string
	nums     []int
	target   int
	expected []int
}

func main() {
	tests := []testCase{
		{desc: "基本案例", nums: []int{2, 7, 11, 15}, target: 9, expected: []int{0, 1}},
		{desc: "答案在中間", nums: []int{3, 2, 4}, target: 6, expected: []int{1, 2}},
		{desc: "重複數字組成答案", nums: []int{3, 3}, target: 6, expected: []int{0, 1}},
		{desc: "含負數", nums: []int{-1, -2, -3, -4, -5}, target: -8, expected: []int{2, 4}},
		{desc: "含零", nums: []int{0, 4, 3, 0}, target: 0, expected: []int{0, 3}},
		{desc: "答案在最後兩個", nums: []int{1, 5, 8, 10, 13}, target: 23, expected: []int{3, 4}},
		{desc: "最小陣列(剛好兩個)", nums: []int{1, 2}, target: 3, expected: []int{0, 1}},
		{desc: "負數與正數混合", nums: []int{-3, 4, 3, 90}, target: 0, expected: []int{0, 2}},
		{desc: "較大數值", nums: []int{230, 863, 916, 585, 981, 404, 316, 785, 88, 12}, target: 1093, expected: []int{0, 1}},
	}

	for i, tc := range tests {
		got := twoSum(tc.nums, tc.target)
		status := "PASS"
		if !sameResult(got, tc.expected, tc.nums, tc.target) {
			status = "FAIL"
		}
		fmt.Printf("Case %d (%s) [%s] (nums=%v, target=%d): got=%v, expected=%v \n",
			i+1, status, tc.desc, tc.nums, tc.target, got, tc.expected)
	}
}

// sameResult 允許索引順序不同,只要兩個索引對應的值加總等於 target 且與 expected 是同一組即可
func sameResult(got, expected, nums []int, target int) bool {
	if len(got) != 2 || len(expected) != 2 {
		return false
	}
	gotSet := map[int]bool{got[0]: true, got[1]: true}
	expSet := map[int]bool{expected[0]: true, expected[1]: true}
	if len(gotSet) != len(expSet) {
		return false
	}
	for k := range gotSet {
		if !expSet[k] {
			return false
		}
	}
	return nums[got[0]]+nums[got[1]] == target
}
