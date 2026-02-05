package p0056

import "sort"

// Time: O(n log n), Space: O(n)
func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return nil
	}

	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i][0] == intervals[j][0] {
			return intervals[i][1] < intervals[j][1]
		}
		return intervals[i][0] < intervals[j][0]
	})

	res := make([][]int, 0, len(intervals))
	cur := []int{intervals[0][0], intervals[0][1]}
	
	for i := 1; i < len(intervals); i++ {
		s, e := intervals[i][0], intervals[i][1]

		// overlap or touching
		if s <= cur[1] {
			if e > cur[1] {
				cur[1] = e
			}
			continue
		}

		res = append(res, []int{cur[0], cur[1]})
		cur[0], cur[1] = s, e
	}

	res = append(res, []int{cur[0], cur[1]})
	return res
}
