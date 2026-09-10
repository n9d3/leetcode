package main

import (
	"container/heap"
	"fmt"
)

type MedianFinder struct {
	// TODO: 你自己設計欄位
	small *maxHeap
	large *minHeap
}

func Constructor() MedianFinder {
	// TODO: 你自己實作
	return MedianFinder{
		small: &maxHeap{},
		large: &minHeap{},
	}
}

func (m *MedianFinder) AddNum(num int) {
	// TODO: 你自己實作
	heap.Push(m.small, num)
	element := heap.Pop(m.small)
	heap.Push(m.large, element)
	if m.small.Len()-m.large.Len() > 1 || m.small.Len()-m.large.Len() < -1 {
		element = heap.Pop(m.large)
		heap.Push(m.small, element)
	}
}

func (m *MedianFinder) FindMedian() float64 {
	// TODO: 你自己實作
	if (m.small.Len()+m.large.Len())%2 == 0 {
		return float64((*m.small)[0]+(*m.large)[0]) / 2
	} else if m.small.Len() > m.large.Len() {
		return float64((*m.small)[0])
	} else {
		return float64((*m.large)[0])
	}
}

type maxHeap []int

func (h maxHeap) Len() int { return len(h) }
func (h maxHeap) Less(i, j int) bool {
	return h[i] > h[j]
}
func (h maxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *maxHeap) Push(x any) {
	*h = append(*h, x.(int))
}
func (h *maxHeap) Pop() any {
	element := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return element
}

type minHeap []int

func (h minHeap) Len() int { return len(h) }
func (h minHeap) Less(i, j int) bool {
	return h[i] < h[j]
}
func (h minHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *minHeap) Push(x any) {
	*h = append(*h, x.(int))
}
func (h *minHeap) Pop() any {
	element := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return element
}

func main() {
	type op struct {
		desc     string
		action   string // "AddNum", "FindMedian"
		num      int
		expected float64
	}

	testCases := []struct {
		desc string
		ops  []op
	}{
		{
			desc: "一般案例，LeetCode官方範例",
			ops: []op{
				{"addNum(1)", "AddNum", 1, 0},
				{"addNum(2)", "AddNum", 2, 0},
				{"findMedian應為1.5", "FindMedian", 0, 1.5},
				{"addNum(3)", "AddNum", 3, 0},
				{"findMedian應為2", "FindMedian", 0, 2},
			},
		},
		{
			desc: "單一元素",
			ops: []op{
				{"addNum(5)", "AddNum", 5, 0},
				{"findMedian應為5", "FindMedian", 0, 5},
			},
		},
		{
			desc: "遞減順序加入，測試不依賴輸入順序",
			ops: []op{
				{"addNum(5)", "AddNum", 5, 0},
				{"addNum(3)", "AddNum", 3, 0},
				{"addNum(1)", "AddNum", 1, 0},
				{"findMedian應為3", "FindMedian", 0, 3},
				{"addNum(2)", "AddNum", 2, 0},
				{"findMedian應為2.5", "FindMedian", 0, 2.5},
			},
		},
	}

	for i, tc := range testCases {
		mf := Constructor()
		fmt.Printf("Case %d (%s):\n", i+1, tc.desc)
		for _, o := range tc.ops {
			switch o.action {
			case "AddNum":
				mf.AddNum(o.num)
				fmt.Printf("  %s\n", o.desc)
			case "FindMedian":
				got := mf.FindMedian()
				status := "PASS"
				if got != o.expected {
					status = "FAIL"
				}
				fmt.Printf("  [%s] %s: got=%v, expected=%v\n", status, o.desc, got, o.expected)
			}
		}
	}
}
