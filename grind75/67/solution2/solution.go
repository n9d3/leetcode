package main

import (
	"container/heap"
	"fmt"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeKLists(lists []*ListNode) *ListNode {
	h := &minHeap{}
	dummy := &ListNode{}
	curr := dummy

	for _, list := range lists {
		if list != nil {
			heap.Push(h, list)
		}
	}

	for h.Len() > 0 {
		node := heap.Pop(h).(*ListNode)
		curr.Next = node
		curr = curr.Next

		if node.Next != nil {
			heap.Push(h, node.Next)
		}
	}

	return dummy.Next
}

type minHeap []*ListNode

func (h minHeap) Len() int { return len(h) }
func (h minHeap) Less(i, j int) bool {
	return h[i].Val < h[j].Val
}
func (h minHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *minHeap) Push(x any) {
	*h = append(*h, x.(*ListNode))
}
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	element := old[n-1]
	*h = old[:n-1]
	return element
}

// 輔助函式：從 slice 建立 Linked List
func buildList(values []int) *ListNode {
	if len(values) == 0 {
		return nil
	}
	nodes := make([]*ListNode, len(values))
	for i, v := range values {
		nodes[i] = &ListNode{Val: v}
	}
	for i := 0; i < len(nodes)-1; i++ {
		nodes[i].Next = nodes[i+1]
	}
	return nodes[0]
}

func listToSlice(head *ListNode) []int {
	var result []int
	for node := head; node != nil; node = node.Next {
		result = append(result, node.Val)
	}
	return result
}

func main() {
	testCases := []struct {
		desc     string
		lists    [][]int
		expected []int
	}{
		{
			desc:     "一般案例，三條鏈結",
			lists:    [][]int{{1, 4, 5}, {1, 3, 4}, {2, 6}},
			expected: []int{1, 1, 2, 3, 4, 4, 5, 6},
		},
		{
			desc:     "空陣列",
			lists:    [][]int{},
			expected: []int{},
		},
		{
			desc:     "包含空鏈結",
			lists:    [][]int{{}},
			expected: []int{},
		},
		{
			desc:     "只有一條鏈結",
			lists:    [][]int{{1, 2, 3}},
			expected: []int{1, 2, 3},
		},
		{
			desc:     "多條鏈結，長度不一，含空鏈結",
			lists:    [][]int{{}, {1}, {}, {2, 3}},
			expected: []int{1, 2, 3},
		},
	}

	for i, tc := range testCases {
		lists := make([]*ListNode, len(tc.lists))
		for i, l := range tc.lists {
			lists[i] = buildList(l)
		}
		got := listToSlice(mergeKLists(lists))

		status := "PASS"
		if fmt.Sprint(got) != fmt.Sprint(tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): lists=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.lists, got, tc.expected)
	}
}
