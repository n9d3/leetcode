package main

import "fmt"

func canFinish(numCourses int, prerequisites [][]int) bool {
	// TODO: 你自己實作
	mp := make(map[int][]int)
	inDegree := make(map[int]int)
	done := 0

	for x := 0; x < len(prerequisites); x++ {
		mp[prerequisites[x][1]] = append(mp[prerequisites[x][1]], prerequisites[x][0])
		inDegree[prerequisites[x][0]]++
	}

	var queue []int
	for course := 0; course < numCourses; course++ {
		if inDegree[course] == 0 {
			queue = append(queue, course)
		}
	}

	for len(queue) > 0 {
		course := queue[0]
		queue = queue[1:]
		done++
		for x := 0; x < len(mp[course]); x++ {
			inDegree[mp[course][x]]--
			if inDegree[mp[course][x]] == 0 {
				queue = append(queue, mp[course][x])
			}
		}

	}

	return done == numCourses
}

func main() {
	testCases := []struct {
		desc          string
		numCourses    int
		prerequisites [][]int
		expected      bool
	}{
		{"一般案例，可以完成", 2, [][]int{{1, 0}}, true},
		{"有環，無法完成", 2, [][]int{{1, 0}, {0, 1}}, false},
		{"沒有先修課要求", 3, [][]int{}, true},
		{"多門課，鏈狀依賴", 4, [][]int{{1, 0}, {2, 1}, {3, 2}}, true},
		{"較複雜的環", 3, [][]int{{1, 0}, {2, 1}, {0, 2}}, false},
		{"單一課程，無先修", 1, [][]int{}, true},
	}

	for i, tc := range testCases {
		got := canFinish(tc.numCourses, tc.prerequisites)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): numCourses=%d, prerequisites=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.numCourses, tc.prerequisites, got, tc.expected)
	}
}
