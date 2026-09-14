package main

import "fmt"

func productExceptSelf(nums []int) []int {
	// TODO: 你自己實作
	right, result := make([]int, len(nums)), make([]int, len(nums))
	right[len(nums)-1] = 1

	for i := len(nums) - 2; i >= 0; i-- {
		right[i] = right[i+1] * nums[i+1]
	}

	temp := 1
	for i := 0; i < len(nums); i++ {
		if i > 0 {
			temp *= nums[i-1]
		}
		result[i] = temp * right[i]
	}

	return result
}

type testCase struct {
	desc     string
	nums     []int
	expected []int
}

func main() {
	tests := []testCase{
		{desc: "基本案例", nums: []int{1, 2, 3, 4}, expected: []int{24, 12, 8, 6}},
		{desc: "含單一個0", nums: []int{1, 2, 0, 4}, expected: []int{0, 0, 8, 0}},
		{desc: "含兩個0", nums: []int{1, 0, 3, 0}, expected: []int{0, 0, 0, 0}},
		{desc: "含負數", nums: []int{-1, 2, -3, 4}, expected: []int{-24, 12, -8, 6}},
		{desc: "兩個元素", nums: []int{3, 5}, expected: []int{5, 3}},
		{desc: "全部都是1", nums: []int{1, 1, 1, 1}, expected: []int{1, 1, 1, 1}},
		{desc: "全部都是負數", nums: []int{-1, -1, -1, -1}, expected: []int{-1, -1, -1, -1}},
		{desc: "含較大數值", nums: []int{10, 3, 5, 6, 2}, expected: []int{180, 600, 360, 300, 900}},
	}

	for i, tc := range tests {
		got := productExceptSelf(tc.nums)
		status := "PASS"
		if !sameInts(got, tc.expected) {
			status = "FAIL"
		}
		fmt.Printf("Case %d (%s) [%s] (nums=%v): got=%v, expected=%v \n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}

func sameInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
