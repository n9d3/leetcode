package main

import "fmt"

/**
 * Definition for singly-linked list.
 */
type ListNode struct {
	Val  int
	Next *ListNode
}

// nums:     []int{1, 2, 3, 4, 5}
//
//	expected: []int{3, 4, 5}, // 奇數個節點，中間是唯一的
//{
//nums:     []int{1, 2, 3, 4, 5, 6},
//expected: []int{4, 5, 6}, // 偶數個節點，取第二個中間節點
//},

func middleNode(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	return slow
}

// ------- 輔助函式 -------

func buildList(nums []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, n := range nums {
		cur.Next = &ListNode{Val: n}
		cur = cur.Next
	}
	return dummy.Next
}

func toSlice(head *ListNode) []int {
	res := []int{}
	for head != nil {
		res = append(res, head.Val)
		head = head.Next
	}
	return res
}

// ------- 測資 -------

type testCase struct {
	nums     []int
	expected []int // 從中間節點開始，往後的所有值
}

func main() {
	testCases := []testCase{
		{
			nums:     []int{1, 2, 3, 4, 5},
			expected: []int{3, 4, 5}, // 奇數個節點，中間是唯一的
		},
		{
			nums:     []int{1, 2, 3, 4, 5, 6},
			expected: []int{4, 5, 6}, // 偶數個節點，取第二個中間節點
		},
		{
			nums:     []int{1},
			expected: []int{1}, // 只有一個節點
		},
		{
			nums:     []int{1, 2},
			expected: []int{2}, // 兩個節點，取第二個
		},
		{
			nums:     []int{1, 2, 3},
			expected: []int{2, 3}, // 三個節點，中間是第二個
		},
		{
			nums:     []int{1, 2, 3, 4, 5, 6, 7},
			expected: []int{4, 5, 6, 7}, // 較長的奇數串列
		},
	}

	for i, tc := range testCases {
		head := buildList(tc.nums)
		result := middleNode(head)
		got := toSlice(result)

		status := "PASS"
		if !equal(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s]: nums=%v => got=%v, expected=%v\n",
			i+1, status, tc.nums, got, tc.expected)
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
