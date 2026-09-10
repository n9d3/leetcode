package main

import (
	"container/heap"
	"fmt"
)

//func leastInterval(tasks []byte, n int) int {
//	freq := make(map[byte]int)
//	for _, t := range tasks {
//		freq[t]++
//	}
//
//	h := &maxHeap{}
//	for _, cnt := range freq {
//		heap.Push(h, cnt)
//	}
//
//	time := 0
//	for h.Len() > 0 {
//		temp := []int{}
//		for i := 0; i <= n; i++ { // 一個「冷卻週期」是 n+1 個時間單位
//			if h.Len() > 0 {
//				cnt := heap.Pop(h).(int)
//				if cnt-1 > 0 {
//					temp = append(temp, cnt-1)
//				}
//			}
//			time++
//			if h.Len() == 0 && len(temp) == 0 {
//				break // 所有工作都做完了，不需要補滿這個週期的閒置時間
//			}
//		}
//		for _, cnt := range temp {
//			heap.Push(h, cnt)
//		}
//	}
//
//	return time
//}

func leastInterval(tasks []byte, n int) int {
	freq := make(map[byte]int)
	for _, task := range tasks {
		freq[task]++
	}

	h := &maxHeap{}
	for _, cnt := range freq {
		heap.Push(h, cnt)
	}

	time := 0
	for h.Len() > 0 {
		temp := []int{}
		for i := 0; i <= n; i++ { // 一個「冷卻週期」是 n+1 個時間單位
			if h.Len() > 0 {
				cnt := heap.Pop(h).(int)
				if cnt-1 > 0 {
					temp = append(temp, cnt-1)
				}
			}
			time++
			if h.Len() == 0 && len(temp) == 0 {
				break // 所有工作都做完了，不需要補滿這個週期的閒置時間
			}
			for _, cnt := range temp {
				heap.Push(h, cnt)
			}
		}
	}

	return time
}

type maxHeap []int

func (h maxHeap) Len() int { return len(h) }
func (h maxHeap) Less(i, j int) bool {
	return h[i] > h[j] // 反過來寫，做出 max-heap
}
func (h maxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *maxHeap) Push(x any) {
	*h = append(*h, x.(int))
}
func (h *maxHeap) Pop() any {
	old := *h
	n := len(old)
	element := old[n-1]
	*h = old[:n-1]
	return element
}

func main() {
	testCases := []struct {
		desc     string
		tasks    []byte
		n        int
		expected int
	}{
		{"一般案例，需要間隔", []byte{'A', 'A', 'A', 'B', 'B', 'B'}, 2, 8},
		{"n=0，不需要間隔", []byte{'A', 'A', 'A', 'B', 'B', 'B'}, 0, 6},
		{"任務種類多，冷卻時間輕鬆填滿", []byte{'A', 'A', 'A', 'B', 'B', 'B', 'C', 'C', 'C', 'D', 'D', 'E'}, 2, 12},
		{"單一任務", []byte{'A'}, 2, 1},
		{"只有一種任務重複多次", []byte{'A', 'A', 'A', 'A'}, 3, 13},
	}

	for i, tc := range testCases {
		got := leastInterval(tc.tasks, tc.n)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): tasks=%v, n=%d => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.tasks, tc.n, got, tc.expected)
	}
}
