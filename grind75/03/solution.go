package main

import (
	"fmt"
	"reflect"
)

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

type ListNode struct {
	Val  int
	Next *ListNode
}

// Input: list1 = [1,2,4], list2 = [1,3,4]
// Output: [1,1,2,3,4,4]

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	result := &ListNode{}
	cur := result

	for list1 != nil || list2 != nil {
		if list1 == nil {
			cur.Next = list2
			break
		} else if list2 == nil {
			cur.Next = list1
			break
		}
		if list1.Val < list2.Val {
			cur.Next = list1
			cur = cur.Next
			list1 = list1.Next
		} else {
			cur.Next = list2
			cur = cur.Next
			list2 = list2.Next
		}
	}

	return result.Next
}

// ------- 以下是輔助測試用的工具函式 -------

// 將 slice 轉成 linked list
func buildList(nums []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, n := range nums {
		cur.Next = &ListNode{Val: n}
		cur = cur.Next
	}
	return dummy.Next
}

// 將 linked list 轉回 slice，方便比較與印出
func toSlice(head *ListNode) []int {
	res := []int{} // 改成非 nil 的空 slice,而不是 var res []int
	for head != nil {
		res = append(res, head.Val)
		head = head.Next
	}
	return res
}

// ------- 測資 -------

type testCase struct {
	list1    []int
	list2    []int
	expected []int
}

func main() {
	testCases := []testCase{
		{
			list1:    []int{1, 2, 4},
			list2:    []int{1, 3, 4},
			expected: []int{1, 1, 2, 3, 4, 4},
		},
		{
			list1:    []int{},
			list2:    []int{},
			expected: []int{},
		},
		{
			list1:    []int{},
			list2:    []int{0},
			expected: []int{0},
		},
		{
			list1:    []int{1, 5, 9},
			list2:    []int{2, 3, 4},
			expected: []int{1, 2, 3, 4, 5, 9},
		},
		{
			list1:    []int{-3, -1, 5},
			list2:    []int{-2, 0, 8},
			expected: []int{-3, -2, -1, 0, 5, 8},
		},
	}

	for i, tc := range testCases {
		l1 := buildList(tc.list1)
		l2 := buildList(tc.list2)

		result := mergeTwoLists(l1, l2)
		got := toSlice(result)

		status := "PASS"
		if !reflect.DeepEqual(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s]: list1=%v list2=%v => got=%v, expected=%v\n",
			i+1, status, tc.list1, tc.list2, got, tc.expected)
	}
}
