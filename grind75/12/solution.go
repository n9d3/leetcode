package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func hasCycle(head *ListNode) bool {
	// TODO: 你自己實作

	slow, fast := head, head

	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next
		if fast == slow {
			return true
		}
	}

	return false
}

// 輔助函式：建立 Linked List，pos 代表環的起點 index（-1 代表無環）
func buildList(values []int, pos int) *ListNode {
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

	if pos != -1 {
		nodes[len(nodes)-1].Next = nodes[pos] // 讓最後一個節點指回 pos，形成環
	}

	return nodes[0]
}

func main() {
	testCases := []struct {
		name     string
		values   []int
		pos      int
		expected bool
	}{
		{
			name:     "範例 1：有環，環在中間",
			values:   []int{3, 2, 0, -4},
			pos:      1,
			expected: true,
		},
		{
			name:     "範例 2：有環，環是自己指自己",
			values:   []int{1, 2},
			pos:      0,
			expected: true,
		},
		{
			name:     "範例 3：無環",
			values:   []int{1},
			pos:      -1,
			expected: false,
		},
		{
			name:     "範例 4：空串列",
			values:   []int{},
			pos:      -1,
			expected: false,
		},
		{
			name:     "範例 5：無環，較長串列",
			values:   []int{1, 2, 3, 4, 5},
			pos:      -1,
			expected: false,
		},
	}

	for _, tc := range testCases {
		head := buildList(tc.values, tc.pos)
		result := hasCycle(head)

		status := "PASS"
		if result != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("[%s] %s\n", status, tc.name)
		fmt.Printf("  預期: %v, 實際: %v\n\n", tc.expected, result)
	}
}
