package main

import "fmt"

func orangesRotting(grid [][]int) int {
	// TODO: 你自己實作
	fresh := 0
	count := 0
	var queue [][]int
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] == 2 {
				queue = append(queue, []int{r, c})
			} else if grid[r][c] == 1 {
				fresh++
			}
		}
	}
	directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for len(queue) > 0 {
		minuteSize := len(queue)
		for x := 0; x < minuteSize; x++ {
			i, j := queue[x][0], queue[x][1]
			for _, dir := range directions {
				if i+dir[0] < 0 || j+dir[1] < 0 || i+dir[0] >= len(grid) || j+dir[1] >= len(grid[0]) {
					continue
				}
				if grid[i+dir[0]][j+dir[1]] == 1 {
					fresh--
					grid[i+dir[0]][j+dir[1]] = 2
					queue = append(queue, []int{i + dir[0], j + dir[1]})
				}
			}
		}
		if minuteSize != len(queue) {
			count++
		}
		queue = queue[minuteSize:]
	}

	if fresh != 0 {
		return -1
	}
	return count
}

func main() {
	testCases := []struct {
		desc     string
		grid     [][]int
		expected int
	}{
		{
			desc: "一般案例",
			grid: [][]int{
				{2, 1, 1},
				{1, 1, 0},
				{0, 1, 1},
			},
			expected: 4,
		},
		{
			desc: "有新鮮橘子永遠腐爛不到，應回傳 -1",
			grid: [][]int{
				{2, 1, 1},
				{0, 1, 1},
				{1, 0, 1},
			},
			expected: -1,
		},
		{
			desc:     "沒有新鮮橘子，一開始就結束",
			grid:     [][]int{{0, 2}},
			expected: 0,
		},
		{
			desc:     "全部都是空格，沒有任何橘子",
			grid:     [][]int{{0, 0, 0}},
			expected: 0,
		},
		{
			desc:     "多個腐爛橘子同時擴散",
			grid:     [][]int{{2, 1, 1}, {1, 1, 1}, {1, 1, 2}},
			expected: 2,
		},
		{
			desc:     "單一新鮮橘子，沒有任何腐爛橘子，永遠不會腐爛",
			grid:     [][]int{{1}},
			expected: -1,
		},
	}

	for i, tc := range testCases {
		gridCopy := make([][]int, len(tc.grid))
		for i, row := range tc.grid {
			gridCopy[i] = make([]int, len(row))
			copy(gridCopy[i], row)
		}

		got := orangesRotting(gridCopy)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): grid=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.grid, got, tc.expected)
	}
}
