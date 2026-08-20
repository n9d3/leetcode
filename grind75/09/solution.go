package main

import (
	"fmt"
	"reflect"
)

func floodFill(image [][]int, sr int, sc int, color int) [][]int {

	originColor := image[sr][sc]
	if color == originColor {
		return image
	}

	var dfs func(r, c int)
	dfs = func(r, c int) {
		// 這裡面可以直接用外面的 oldColor、color、image，不用當參數傳
		if r < 0 || c < 0 || r >= len(image) || c >= len(image[0]) {
			return
		}

		if image[r][c] == originColor {
			image[r][c] = color
		} else {
			return
		}

		dfs(r-1, c)
		dfs(r+1, c)
		dfs(r, c-1)
		dfs(r, c+1)
	}

	dfs(sr, sc)

	return image
}

func main() {
	testCases := []struct {
		name     string
		image    [][]int
		sr       int
		sc       int
		color    int
		expected [][]int
	}{
		{
			name: "範例 1：基本案例",
			image: [][]int{
				{1, 1, 1},
				{1, 1, 0},
				{1, 0, 1},
			},
			sr:    1,
			sc:    1,
			color: 2,
			expected: [][]int{
				{2, 2, 2},
				{2, 2, 0},
				{2, 0, 1},
			},
		},
		{
			name: "範例 2：起始點顏色跟目標顏色相同",
			image: [][]int{
				{0, 0, 0},
				{0, 0, 0},
			},
			sr:    0,
			sc:    0,
			color: 0,
			expected: [][]int{
				{0, 0, 0},
				{0, 0, 0},
			},
		},
		{
			name: "範例 3：單一像素",
			image: [][]int{
				{0},
			},
			sr:    0,
			sc:    0,
			color: 3,
			expected: [][]int{
				{3},
			},
		},
		{
			name: "範例 4：起始點在邊界",
			image: [][]int{
				{1, 1, 1},
				{1, 1, 0},
				{1, 0, 1},
			},
			sr:    1,
			sc:    0,
			color: 2,
			expected: [][]int{
				{2, 2, 2},
				{2, 2, 0},
				{2, 0, 1},
			},
		},
	}

	for _, tc := range testCases {
		result := floodFill(tc.image, tc.sr, tc.sc, tc.color)
		pass := reflect.DeepEqual(result, tc.expected)

		status := "PASS"
		if !pass {
			status = "FAIL"
		}

		fmt.Printf("[%s] %s\n", status, tc.name)
		if !pass {
			fmt.Printf("  輸入: sr=%d, sc=%d, color=%d\n", tc.sr, tc.sc, tc.color)
			fmt.Printf("  預期: %v\n", tc.expected)
			fmt.Printf("  實際: %v\n", result)
		}
	}
}
