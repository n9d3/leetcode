package main

import (
	"fmt"
	"reflect"
)

func productExceptSelf1(nums []int) []int {
	// TODO: 你自己實作

	left := make([]int, len(nums))
	right := make([]int, len(nums))
	result := make([]int, len(nums))

	left[0] = 1 // 左邊沒有任何數字，乘積是 1（乘法單位元）
	right[len(nums)-1] = 1
	for i := 1; i < len(nums); i++ {
		left[i] = left[i-1] * nums[i-1]
	}

	for i := len(nums) - 2; i >= 0; i-- {
		right[i] = right[i+1] * nums[i+1]
	}

	for i := 0; i < len(nums); i++ {
		result[i] = left[i] * right[i]
	}

	return result
}

func productExceptSelf(nums []int) []int {
	// TODO: 你自己實作

	result := make([]int, len(nums))

	result[0] = 1 // 左邊沒有任何數字，乘積是 1（乘法單位元）
	for i := 1; i < len(nums); i++ {
		result[i] = result[i-1] * nums[i-1]
	}

	rightProduct := 1
	for i := len(nums) - 1; i >= 0; i-- {
		result[i] = rightProduct * result[i]
		rightProduct = rightProduct * nums[i]
	}

	return result
}

func main() {
	testCases := []struct {
		desc     string
		nums     []int
		expected []int
	}{
		{"一般案例", []int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{"含負數", []int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
		{"兩個元素", []int{3, 5}, []int{5, 3}},
		{"含多個零", []int{0, 0, 2, 3}, []int{0, 0, 0, 0}},
		{"含負數但無零", []int{-2, -3, 4}, []int{-12, -8, 6}},
	}

	for i, tc := range testCases {
		got := productExceptSelf(tc.nums)

		status := "PASS"
		if !reflect.DeepEqual(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): nums=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.nums, got, tc.expected)
	}
}
