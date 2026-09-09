package main

import "fmt"

func largestRectangleArea(heights []int) int {
	// TODO: 你自己實作
	var stack []int
	var maxArea int

	for i := 0; i < len(heights); i++ {
		if len(stack) == 0 || heights[i] >= heights[stack[len(stack)-1]] {
			stack = append(stack, i)
		} else {
			for len(stack) > 0 && heights[i] < heights[stack[len(stack)-1]] {
				edgeIndex := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				var width int
				if len(stack) == 0 {
					width = i
				} else {
					width = i - stack[len(stack)-1] - 1 // i - (新stack頂端的index) - 1
				}
				maxArea = max(maxArea, heights[edgeIndex]*width)
			}
			stack = append(stack, i) // ← 加上這行
		}
	}

	for len(stack) > 0 {
		edgeIndex := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		var width int
		if len(stack) == 0 {
			width = len(heights)
		} else {
			width = len(heights) - stack[len(stack)-1] - 1
		}

		maxArea = max(maxArea, heights[edgeIndex]*width)
	}

	return maxArea
}

func main() {
	testCases := []struct {
		desc     string
		heights  []int
		expected int
	}{
		{"一般案例", []int{2, 1, 5, 6, 2, 3}, 10},
		{"遞增陣列", []int{2, 4}, 4},
		{"單一柱子", []int{5}, 5},
		{"全部相同高度", []int{3, 3, 3, 3}, 12},
		{"遞減陣列", []int{5, 4, 3, 2, 1}, 9},
		{"含高度0", []int{2, 0, 2}, 2},
	}

	for i, tc := range testCases {
		got := largestRectangleArea(tc.heights)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): heights=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.heights, got, tc.expected)
	}
}
