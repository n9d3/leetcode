package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

//Input: head = [1,2,3,4,5]
//Output: [5,4,3,2,1]

func reverseList(head *ListNode) *ListNode {
	// TODO: 你自己實作

	var ans *ListNode
	ans = nil
	for head != nil {
		nextNode := head.Next
		head.Next = ans
		ans = head
		head = nextNode
	}

	return ans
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

// 輔助函式：把 Linked List 轉成 slice 方便比對
func listToSlice(head *ListNode) []int {
	var result []int
	for node := head; node != nil; node = node.Next {
		result = append(result, node.Val)
	}
	return result
}

func main() {
	testCases := []struct {
		name     string
		values   []int
		expected []int
	}{
		{
			name:     "範例 1：一般案例",
			values:   []int{1, 2, 3, 4, 5},
			expected: []int{5, 4, 3, 2, 1},
		},
		{
			name:     "範例 2：兩個節點",
			values:   []int{1, 2},
			expected: []int{2, 1},
		},
		{
			name:     "範例 3：空串列",
			values:   []int{},
			expected: []int{},
		},
		{
			name:     "範例 4：單一節點",
			values:   []int{1},
			expected: []int{1},
		},
	}

	for _, tc := range testCases {
		head := buildList(tc.values)
		result := reverseList(head)
		resultSlice := listToSlice(result)

		status := "PASS"
		if fmt.Sprint(resultSlice) != fmt.Sprint(tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("[%s] %s\n", status, tc.name)
		fmt.Printf("  輸入: %v, 預期: %v, 實際: %v\n\n", tc.values, tc.expected, resultSlice)
	}
}
