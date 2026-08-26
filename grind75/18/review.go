package main

func reverseListReview(head *ListNode) *ListNode {

	var result *ListNode

	for head != nil {
		next := head.Next
		head.Next = result
		result = head
		head = next

	}

	return result
}
