package main

import (
	"container/heap"
	"fmt"
	"reflect"
	"sort"
)

func kClosest(points [][]int, k int) [][]int {
	// TODO: 你自己實作
	type pointDist struct {
		point []int
		dist  int
	}

	pd := make([]pointDist, len(points))
	for i, p := range points {
		pd[i] = pointDist{p, p[0]*p[0] + p[1]*p[1]}
	}

	sort.Slice(pd, func(i, j int) bool {
		return pd[i].dist < pd[j].dist
	})

	result := make([][]int, k)
	for x := 0; x < k; x++ {
		result[x] = pd[x].point
	}

	return result
}

type pointDist struct {
	point []int
	dist  int
}

type maxHeap []pointDist

func (h maxHeap) Len() int { return len(h) }
func (h maxHeap) Less(i, j int) bool {
	// 你來想想看，Max Heap 的話這裡該怎麼寫？
	return h[i].dist > h[j].dist
}
func (h maxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *maxHeap) Push(x any) {
	// 提示：把 x 轉型回 pointDist，append 到 *h 上
	*h = append(*h, x.(pointDist))
}
func (h *maxHeap) Pop() any {
	// 提示：拿出 slice 最後一個元素，並把 slice 縮短
	element := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return element
}

func kClosestHeap(points [][]int, k int) [][]int {
	h := &maxHeap{}

	for _, p := range points {
		if h.Len() < k {
			heap.Push(h, pointDist{
				p, p[0]*p[0] + p[1]*p[1],
			})
		} else {
			if (*h)[0].dist > p[0]*p[0]+p[1]*p[1] {
				heap.Pop(h)
				heap.Push(h, pointDist{
					p, p[0]*p[0] + p[1]*p[1],
				})
			}
		}
	}

	result := make([][]int, k)
	i := 0
	for h.Len() > 0 {
		e := heap.Pop(h).(pointDist)
		result[i] = e.point
		i++
	}

	return result
}

// 輔助函式：因為答案的順序不要求固定，比較前先各自排序（用距離+座標排序確保穩定比較）
func normalize(points [][]int) [][]int {
	sorted := make([][]int, len(points))
	copy(sorted, points)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	return sorted
}

func main() {
	testCases := []struct {
		desc     string
		points   [][]int
		k        int
		expected [][]int
	}{
		{
			desc:     "一般案例",
			points:   [][]int{{1, 3}, {-2, 2}},
			k:        1,
			expected: [][]int{{-2, 2}},
		},
		{
			desc:     "k 等於總點數，全部回傳",
			points:   [][]int{{3, 3}, {5, -1}, {-2, 4}},
			k:        3,
			expected: [][]int{{3, 3}, {5, -1}, {-2, 4}},
		},
		{
			desc:     "含負座標與零",
			points:   [][]int{{0, 1}, {1, 0}},
			k:        2,
			expected: [][]int{{0, 1}, {1, 0}},
		},
		{
			desc:     "只取部分，需要排除距離較遠的點",
			points:   [][]int{{1, 1}, {2, 2}, {3, 3}, {0, 0}},
			k:        2,
			expected: [][]int{{0, 0}, {1, 1}},
		},
		{
			desc:     "單一點",
			points:   [][]int{{5, 5}},
			k:        1,
			expected: [][]int{{5, 5}},
		},
	}

	for i, tc := range testCases {
		got := kClosestHeap(tc.points, tc.k)

		status := "PASS"
		if !reflect.DeepEqual(normalize(got), normalize(tc.expected)) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): points=%v, k=%d => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.points, tc.k, got, tc.expected)
	}
}
