package main

import (
	"fmt"
	"reflect"
)

func spiralOrder(matrix [][]int) []int {
	// TODO: 你自己實作
	top, bottom := 0, len(matrix)-1
	left, right := 0, len(matrix[0])-1
	var result []int

	for top <= bottom && left <= right {
		for i := left; i <= right; i++ {
			result = append(result, matrix[top][i])
		}
		top += 1
		if top <= bottom && left <= right {
			for i := top; i <= bottom; i++ {
				result = append(result, matrix[i][right])
			}
			right--
		}
		if top <= bottom && left <= right {
			for i := right; i >= left; i-- {
				result = append(result, matrix[bottom][i])
			}
			bottom--
		}

		if top <= bottom && left <= right {
			for i := bottom; i >= top; i-- {
				result = append(result, matrix[i][left])
			}
			left++
		}
	}

	return result
}

func main() {
	testCases := []struct {
		desc     string
		matrix   [][]int
		expected []int
	}{
		{
			desc:     "一般案例，3x3正方形",
			matrix:   [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			expected: []int{1, 2, 3, 6, 9, 8, 7, 4, 5},
		},
		{
			desc:     "長方形矩陣，行多於列",
			matrix:   [][]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}},
			expected: []int{1, 2, 3, 4, 8, 12, 11, 10, 9, 5, 6, 7},
		},
		{
			desc:     "單一行",
			matrix:   [][]int{{1, 2, 3, 4}},
			expected: []int{1, 2, 3, 4},
		},
		{
			desc:     "單一列",
			matrix:   [][]int{{1}, {2}, {3}},
			expected: []int{1, 2, 3},
		},
		{
			desc:     "單一元素",
			matrix:   [][]int{{1}},
			expected: []int{1},
		},
	}

	for i, tc := range testCases {
		got := spiralOrder(tc.matrix)

		status := "PASS"
		if !reflect.DeepEqual(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): matrix=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.matrix, got, tc.expected)
	}
}
