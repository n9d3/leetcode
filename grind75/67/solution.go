package main

import (
	"fmt"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func mergeKLists(lists []*ListNode) *ListNode {
	// TODO: 你自己實作
	if len(lists) == 0 {
		return nil
	}
	for len(lists) > 1 {
		var next []*ListNode
		for i := 0; i < len(lists); i += 2 {
			if i+1 < len(lists) {
				next = append(next, mergeTwoSortList(lists[i], lists[i+1]))
			} else {
				next = append(next, lists[i])
			}
		}
		lists = next
	}

	return lists[0]
}

func mergeTwoSortList(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	curr := dummy
	for l1 != nil && l2 != nil {
		if l1.Val >= l2.Val {
			curr.Next = l2
			l2 = l2.Next
		} else {
			curr.Next = l1
			l1 = l1.Next
		}
		curr = curr.Next
	}
	if l1 == nil {
		curr.Next = l2
	} else if l2 == nil {
		curr.Next = l1
	}

	return dummy.Next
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
