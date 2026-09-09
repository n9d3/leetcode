package main

import (
	"fmt"
	"reflect"
	"sort"
)

func findMinHeightTrees(n int, edges [][]int) []int {
	// TODO: 你自己實作
	if n == 1 {
		return []int{0}
	}

	adjList := make([][]int, n) // adjList[i] = 節點i連接到哪些節點
	degree := make([]int, n)    // degree[i] = 節點i目前的連接數

	for _, edge := range edges {
		adjList[edge[0]] = append(adjList[edge[0]], edge[1])
		adjList[edge[1]] = append(adjList[edge[1]], edge[0])
		degree[edge[0]]++
		degree[edge[1]]++
	}

	var queue []int
	for i, d := range degree {
		if d == 1 {
			queue = append(queue, i)
		}
	}

	remaining := n
	for len(queue) > 0 && remaining > 2 {
		layerSize := len(queue)
		for i := 0; i < layerSize; i++ {
			node := queue[i]
			remaining--
			for _, a := range adjList[node] {
				degree[a]--
				if degree[a] == 1 {
					queue = append(queue, a)
				}
			}
		}
		queue = queue[layerSize:]
	}

	return queue
}

func normalize(nums []int) []int {
	result := append([]int{}, nums...)
	sort.Ints(result)
	return result
}

func main() {
	testCases := []struct {
		desc     string
		n        int
		edges    [][]int
		expected []int
	}{
		{
			desc:     "一般案例，兩個中心點",
			n:        4,
			edges:    [][]int{{1, 0}, {1, 2}, {1, 3}},
			expected: []int{1},
		},
		{
			desc:     "較長的鏈狀圖，兩個中心點",
			n:        6,
			edges:    [][]int{{3, 0}, {3, 1}, {3, 2}, {3, 4}, {5, 4}},
			expected: []int{3, 4},
		},
		{
			desc:     "單一節點，沒有邊",
			n:        1,
			edges:    [][]int{},
			expected: []int{0},
		},
		{
			desc:     "兩個節點，一條邊",
			n:        2,
			edges:    [][]int{{0, 1}},
			expected: []int{0, 1},
		},
	}

	for i, tc := range testCases {
		got := findMinHeightTrees(tc.n, tc.edges)

		status := "PASS"
		if !reflect.DeepEqual(normalize(got), normalize(tc.expected)) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): n=%d, edges=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.n, tc.edges, tc.expected)
	}
}
