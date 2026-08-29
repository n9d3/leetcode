package main

import (
	"fmt"
	"reflect"
	"sort"
)

func merge(intervals [][]int) [][]int {
	// TODO: 你自己實作
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	var result [][]int
	cur := intervals[0]
	for i := 1; i < len(intervals); i++ {
		if cur[1] < intervals[i][0] {
			result = append(result, cur)
			cur = []int{intervals[i][0], intervals[i][1]}
		} else {
			cur = []int{cur[0], max(cur[1], intervals[i][1])}
		}
	}
	result = append(result, cur)

	return result
}

func main() {
	testCases := []struct {
		desc      string
		intervals [][]int
		expected  [][]int
	}{
		{
			desc:      "一般案例，需合併重疊區間",
			intervals: [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}},
			expected:  [][]int{{1, 6}, {8, 10}, {15, 18}},
		},
		{
			desc:      "相鄰區間邊界剛好接上，也算重疊需合併",
			intervals: [][]int{{1, 4}, {4, 5}},
			expected:  [][]int{{1, 5}},
		},
		{
			desc:      "沒有任何重疊",
			intervals: [][]int{{1, 2}, {3, 4}, {5, 6}},
			expected:  [][]int{{1, 2}, {3, 4}, {5, 6}},
		},
		{
			desc:      "單一區間",
			intervals: [][]int{{1, 4}},
			expected:  [][]int{{1, 4}},
		},
		{
			desc:      "輸入未排序，需要先排序才能正確合併",
			intervals: [][]int{{5, 6}, {1, 3}, {2, 4}},
			expected:  [][]int{{1, 4}, {5, 6}},
		},
		{
			desc:      "一個區間完全包含另一個",
			intervals: [][]int{{1, 10}, {2, 3}, {4, 5}},
			expected:  [][]int{{1, 10}},
		},
	}

	for i, tc := range testCases {
		got := merge(tc.intervals)

		status := "PASS"
		if !reflect.DeepEqual(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): intervals=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.intervals, got, tc.expected)
	}
}
