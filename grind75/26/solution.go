package main

import (
	"fmt"
	"reflect"
)

//Input: intervals = [[1,3],[6,9]], newInterval = [2,5]
//Output: [[1,5],[6,9]]

//Input: intervals = [[1,2],[3,5],[6,7],[8,10],[12,16]], newInterval = [4,8]
//Output: [[1,2],[3,10],[12,16]]

func insert(intervals [][]int, newInterval []int) [][]int {
	// TODO: 你自己實作
	var result [][]int

	for _, interval := range intervals {
		if interval[1] < newInterval[0] {
			result = append(result, interval)
		} else if interval[0] > newInterval[1] {
			result = append(result, newInterval)
			newInterval = interval
		} else {
			newInterval = []int{min(interval[0], newInterval[0]), max(interval[1], newInterval[1])}
		}
	}
	result = append(result, newInterval)

	return result
}

func main() {
	testCases := []struct {
		desc        string
		intervals   [][]int
		newInterval []int
		expected    [][]int
	}{
		{
			desc:        "一般案例，需合併中間區間",
			intervals:   [][]int{{1, 3}, {6, 9}},
			newInterval: []int{2, 5},
			expected:    [][]int{{1, 5}, {6, 9}},
		},
		{
			desc:        "需合併多個重疊區間",
			intervals:   [][]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}, {12, 16}},
			newInterval: []int{4, 8},
			expected:    [][]int{{1, 2}, {3, 10}, {12, 16}},
		},
		{
			desc:        "空陣列，直接插入",
			intervals:   [][]int{},
			newInterval: []int{5, 7},
			expected:    [][]int{{5, 7}},
		},
		{
			desc:        "新區間插在最前面，不重疊",
			intervals:   [][]int{{3, 5}, {6, 7}},
			newInterval: []int{1, 2},
			expected:    [][]int{{1, 2}, {3, 5}, {6, 7}},
		},
		{
			desc:        "新區間插在最後面，不重疊",
			intervals:   [][]int{{1, 2}, {3, 5}},
			newInterval: []int{6, 8},
			expected:    [][]int{{1, 2}, {3, 5}, {6, 8}},
		},
		{
			desc:        "新區間完全覆蓋所有現有區間",
			intervals:   [][]int{{2, 3}, {4, 5}, {6, 7}},
			newInterval: []int{1, 10},
			expected:    [][]int{{1, 10}},
		},
	}

	for i, tc := range testCases {
		got := insert(tc.intervals, tc.newInterval)

		status := "PASS"
		if !reflect.DeepEqual(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): intervals=%v, newInterval=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.intervals, tc.newInterval, got, tc.expected)
	}
}
