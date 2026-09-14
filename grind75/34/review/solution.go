package main

import "fmt"

func canFinish(numCourses int, prerequisites [][]int) bool {
	mp := make(map[int][]int, numCourses)
	inDegree := make(map[int]int, numCourses)
	done := 0
	for i := 0; i < len(prerequisites); i++ {
		mp[prerequisites[i][1]] = append(mp[prerequisites[i][1]], prerequisites[i][0])
		inDegree[prerequisites[i][0]]++
	}

	var queue []int
	for i := 0; i < numCourses; i++ {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	for len(queue) > 0 {
		course := queue[0]
		queue = queue[1:]
		done++
		for i := 0; i < len(mp[course]); i++ {
			inDegree[mp[course][i]]--
			if inDegree[mp[course][i]] == 0 {
				queue = append(queue, mp[course][i])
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
