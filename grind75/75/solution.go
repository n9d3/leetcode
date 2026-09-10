package main

import (
	"fmt"
	"sort"
)

func jobScheduling(startTime []int, endTime []int, profit []int) int {
	// TODO: 你自己實作
	type job struct {
		start, end, profit int
	}
	var jobs []job
	for i := 0; i < len(startTime); i++ {
		jobs = append(jobs, job{
			startTime[i], endTime[i], profit[i],
		})
	}

	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].end < jobs[j].end
	})

	dp := make([]int, len(jobs)+1)
	dp[0] = 0

	for i := 1; i <= len(jobs); i++ {
		currentJob := jobs[i-1]

		// 不做這個工作
		skipProfit := dp[i-1]

		dp[i] = skipProfit
		takeProfit := currentJob.profit + dp[0] // 預設：假設找不到任何更早的工作可疊加

		// 做這個工作：找最後一個end <= currentJob.start的位置
		//for j := i - 2; j >= 0; j-- {
		//	if jobs[j].end <= currentJob.start {
		//		takeProfit = currentJob.profit + dp[j+1]
		//		break
		//	}
		//}
		left, right := 0, i-2
		for left <= right {
			mid := left + (right-left)/2
			if jobs[mid].end <= currentJob.start {
				takeProfit = currentJob.profit + dp[mid+1]
				left = mid + 1
			} else {
				right = mid - 1
			}
		}

		dp[i] = max(dp[i], takeProfit)
	}

	return dp[len(jobs)]
}

func main() {
	testCases := []struct {
		desc      string
		startTime []int
		endTime   []int
		profit    []int
		expected  int
	}{
		{
			desc:      "一般案例",
			startTime: []int{1, 2, 3, 3},
			endTime:   []int{3, 4, 5, 6},
			profit:    []int{50, 10, 40, 70},
			expected:  120,
		},
		{
			desc:      "所有工作都不重疊，全部都做",
			startTime: []int{1, 2, 3, 4, 6},
			endTime:   []int{3, 5, 10, 6, 9},
			profit:    []int{20, 20, 100, 70, 60},
			expected:  150,
		},
		{
			desc:      "工作互相重疊,只能選一個",
			startTime: []int{1, 1, 1},
			endTime:   []int{2, 3, 4},
			profit:    []int{5, 6, 4},
			expected:  6,
		},
		{
			desc:      "單一工作",
			startTime: []int{1},
			endTime:   []int{2},
			profit:    []int{100},
			expected:  100,
		},
	}

	for i, tc := range testCases {
		got := jobScheduling(tc.startTime, tc.endTime, tc.profit)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): startTime=%v, endTime=%v, profit=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.startTime, tc.endTime, tc.profit, got, tc.expected)
	}
}
