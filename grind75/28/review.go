package main

import "container/heap"

type pointDist2 struct {
	point []int
	dist  int
}

type maxHeap2 []pointDist2

func (h maxHeap2) Len() int { return len(h) }
func (h maxHeap2) Less(i, j int) bool {
	// 你來想想看，Max Heap 的話這裡該怎麼寫？
	return h[i].dist > h[j].dist
}
func (h maxHeap2) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *maxHeap2) Push(x any) {
	// 提示：把 x 轉型回 pointDist，append 到 *h 上
	*h = append(*h, x.(pointDist2))
}
func (h *maxHeap2) Pop() any {
	// 提示：拿出 slice 最後一個元素，並把 slice 縮短
	element := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return element
}

func kClosestReview(points [][]int, k int) [][]int {
	h := &maxHeap2{}

	for _, p := range points {
		if h.Len() < k {
			heap.Push(h, pointDist2{
				p, p[0]*p[0] + p[1]*p[1],
			})
		} else {
			if (*h)[0].dist > p[0]*p[0]+p[1]*p[1] {
				heap.Pop(h)
				heap.Push(h, pointDist2{
					p, p[0]*p[0] + p[1]*p[1],
				})
			}
		}
	}

	var result [][]int
	for h.Len() > 0 {
		e := heap.Pop(h)
		result = append(result, e.(pointDist2).point)
	}

	return result
}
