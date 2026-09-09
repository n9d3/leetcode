package main

import (
	"fmt"
	"reflect"
)

func updateMatrix(mat [][]int) [][]int {
	result := make([][]int, len(mat))
	for i := range result {
		result[i] = make([]int, len(mat[i]))
	}

	var queue [][]int
	for i := 0; i < len(mat); i++ {
		for j := 0; j < len(mat[i]); j++ {
			if mat[i][j] == 0 {
				result[i][j] = 0
				queue = append(queue, []int{i, j})
			} else {
				result[i][j] = -1
			}
		}
	}

	directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for len(queue) > 0 {
		r, c := queue[0][0], queue[0][1]
		queue = queue[1:]
		for _, dir := range directions {
			nr, nc := r+dir[0], c+dir[1]
			if nr < 0 || nc < 0 || nr >= len(mat) || nc >= len(mat[0]) {
				continue
			} else if result[nr][nc] != -1 {
				continue
			} else {
				result[nr][nc] = result[r][c] + 1
				queue = append(queue, []int{nr, nc})
			}
		}
	}

	return result
}

func main() {
	testCases := []struct {
		desc     string
		mat      [][]int
		expected [][]int
	}{
		{
			desc:     "一般案例",
			mat:      [][]int{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}},
			expected: [][]int{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}},
		},
		{
			desc:     "1 在邊角，需要多步才能到 0",
			mat:      [][]int{{0, 0, 0}, {0, 1, 0}, {1, 1, 1}},
			expected: [][]int{{0, 0, 0}, {0, 1, 0}, {1, 2, 1}},
		},
		{
			desc:     "單一元素，本身是 0",
			mat:      [][]int{{0}},
			expected: [][]int{{0}},
		},
		{
			desc:     "全部都是 0",
			mat:      [][]int{{0, 0}, {0, 0}},
			expected: [][]int{{0, 0}, {0, 0}},
		},
		{
			desc:     "只有一個 0，其餘都是 1",
			mat:      [][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}},
			expected: [][]int{{2, 1, 2}, {1, 0, 1}, {2, 1, 2}},
		},
	}

	for i, tc := range testCases {
		got := updateMatrix(tc.mat)

		status := "PASS"
		if !reflect.DeepEqual(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): mat=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.mat, got, tc.expected)
	}
}
