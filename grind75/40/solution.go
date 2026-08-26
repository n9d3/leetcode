package main

import (
	"fmt"
)

func numIslands(grid [][]byte) int {
	// TODO: 你自己實作

	count := 0
	directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] == '1' {
				count++
				var queue [][]int
				queue = append(queue, []int{r, c})

				for len(queue) > 0 {
					x, y := queue[0][0], queue[0][1]
					queue = queue[1:]
					if x < 0 || y < 0 || x >= len(grid) || y >= len(grid[0]) {
						continue
					}
					if grid[x][y] == '1' {
						grid[x][y] = '0'
						for _, dir := range directions {
							queue = append(queue, []int{x + dir[0], y + dir[1]})
						}
					}
				}
			}
		}
	}

	return count
}

func main() {
	testCases := []struct {
		desc     string
		grid     [][]byte
		expected int
	}{
		{
			desc: "一般案例，一座大島",
			grid: [][]byte{
				{'1', '1', '1', '1', '0'},
				{'1', '1', '0', '1', '0'},
				{'1', '1', '0', '0', '0'},
				{'0', '0', '0', '0', '0'},
			},
			expected: 1,
		},
		{
			desc: "多座獨立小島",
			grid: [][]byte{
				{'1', '1', '0', '0', '0'},
				{'1', '1', '0', '0', '0'},
				{'0', '0', '1', '0', '0'},
				{'0', '0', '0', '1', '1'},
			},
			expected: 3,
		},
		{
			desc: "全部是水",
			grid: [][]byte{
				{'0', '0'},
				{'0', '0'},
			},
			expected: 0,
		},
		{
			desc: "全部是陸地",
			grid: [][]byte{
				{'1', '1'},
				{'1', '1'},
			},
			expected: 1,
		},
		{
			desc:     "空矩陣",
			grid:     [][]byte{},
			expected: 0,
		},
		{
			desc: "對角線相連不算同一座島",
			grid: [][]byte{
				{'1', '0'},
				{'0', '1'},
			},
			expected: 2,
		},
	}

	for i, tc := range testCases {
		// 複製一份，因為 numIslands 通常會修改原始矩陣
		gridCopy := make([][]byte, len(tc.grid))
		for i, row := range tc.grid {
			gridCopy[i] = make([]byte, len(row))
			copy(gridCopy[i], row)
		}

		got := numIslands(gridCopy)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): grid=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.grid, got, tc.expected)
	}
}
