package main

import "fmt"

func maxArea(height []int) int {
	// TODO: 你自己實作
	left, right := 0, len(height)-1

	var result int
	for left < right {
		contain := (right - left) * min(height[left], height[right])
		result = max(result, contain)

		if height[left] < height[right] {
			left++
		} else {
			right--
		}
	}

	return result
}

func main() {
	testCases := []struct {
		desc     string
		height   []int
		expected int
	}{
		{"一般案例", []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49},
		{"兩個元素", []int{1, 1}, 1},
		{"遞增陣列", []int{1, 2, 3, 4, 5}, 6},
		{"最高的兩根在兩端", []int{4, 3, 2, 1, 4}, 16},
		{"全部相同高度", []int{2, 2, 2, 2}, 6},
		{"最高的柱子被較矮的包夾，不能只看最高", []int{1, 2, 1}, 2},
	}

	for i, tc := range testCases {
		got := maxArea(tc.height)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): height=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.height, got, tc.expected)
	}
}
