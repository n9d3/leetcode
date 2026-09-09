package main

import "fmt"

func leastInterval(tasks []byte, n int) int {
	// TODO: 你自己實作

	// (maxCount - 1) × (n + 1) + maxCountTask
	maxCount := 0
	maxCountTask := 0

	mp := make(map[byte]int, len(tasks))
	for _, task := range tasks {
		mp[task]++
		if mp[task] > maxCount {
			maxCount = mp[task]
		}
	}

	for _, m := range mp {
		if m == maxCount {
			maxCountTask++
		}
	}

	return max((maxCount-1)*(n+1)+maxCountTask, len(tasks))
}

func main() {
	testCases := []struct {
		desc     string
		tasks    []byte
		n        int
		expected int
	}{
		{"一般案例，需要間隔", []byte{'A', 'A', 'A', 'B', 'B', 'B'}, 2, 8},
		{"n=0，不需要間隔", []byte{'A', 'A', 'A', 'B', 'B', 'B'}, 0, 6},
		{"任務種類多，冷卻時間輕鬆填滿", []byte{'A', 'A', 'A', 'B', 'B', 'B', 'C', 'C', 'C', 'D', 'D', 'E'}, 2, 12},
		{"單一任務", []byte{'A'}, 2, 1},
		{"只有一種任務重複多次", []byte{'A', 'A', 'A', 'A'}, 3, 13},
	}

	for i, tc := range testCases {
		got := leastInterval(tc.tasks, tc.n)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): tasks=%v, n=%d => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.tasks, tc.n, got, tc.expected)
	}
}
