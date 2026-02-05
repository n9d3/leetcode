package p0057

func insert(intervals [][]int, newInterval []int) [][]int {
	var ans [][]int

	i := 0

	// 1) left part
	for i < len(intervals) && intervals[i][1] < newInterval[0] {
		ans = append(ans, intervals[i])
		i++
	}

	// 2) merge part
	for i < len(intervals) && intervals[i][0] <= newInterval[1] {
		newInterval[0] = min(newInterval[0], intervals[i][0])
		newInterval[1] = max(newInterval[1], intervals[i][1])
		i++
	}
	ans = append(ans, newInterval)

	// 3) right part
	for i < len(intervals) {
		ans = append(ans, intervals[i])
		i++
	}

	return ans
}
