package main

import "fmt"

func trap(height []int) int {
	left, right := 0, len(height)-1
	maxLeft, maxRight := 0, 0
	var total int
	for left <= right {
		if maxLeft < maxRight {
			maxLeft = max(maxLeft, height[left])
			total += maxLeft - height[left]
			left++
		} else {
			maxRight = max(maxRight, height[right])
			total += maxRight - height[right]
			right--
		}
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
