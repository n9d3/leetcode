package main

import "fmt"

func trap(height []int) int {
	// TODO: 你自己實作
	leftMax := make([]int, len(height))
	leftMax[0] = height[0]
	for i := 1; i < len(height); i++ {
		leftMax[i] = max(leftMax[i-1], height[i])
	}

	rightMax := make([]int, len(height))
	rightMax[len(height)-1] = height[len(height)-1]
	for i := len(height) - 2; i >= 0; i-- {
		rightMax[i] = max(rightMax[i+1], height[i])
	}

	total := 0
	for i := 0; i < len(height); i++ {
		total += min(leftMax[i], rightMax[i]) - height[i]
	}

	return total
}

func main() {
	testCases := []struct {
		desc     string
		height   []int
		expected int
	}{
		{"一般案例", []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6},
		{"遞增陣列，無法積水", []int{1, 2, 3, 4, 5}, 0},
		{"遞減陣列，無法積水", []int{5, 4, 3, 2, 1}, 0},
		{"單一凹槽", []int{4, 2, 3}, 1},
		{"對稱的高低不同", []int{4, 2, 0, 3, 2, 5}, 9},
		{"單一元素", []int{5}, 0},
	}

	for i, tc := range testCases {
		got := trap(tc.height)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): height=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.height, got, tc.expected)
	}
}
