package main

import (
	"fmt"
	"reflect"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func rightSideView(root *TreeNode) []int {
	// TODO: 你自己實作
	if root == nil {
		return []int{}
	}

	queue := []*TreeNode{root}
	var result []int

	for len(queue) > 0 {
		size := len(queue)

		for i := 0; i < size; i++ {
			node := queue[i]
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		result = append(result, queue[:size][size-1].Val)
		queue = queue[size:]
	}

	return result
}

// 輔助函式：從 slice 建立二元樹（level-order，nil 代表空節點）
func buildTree(values []interface{}) *TreeNode {
	if len(values) == 0 || values[0] == nil {
		return nil
	}
	nodes := make([]*TreeNode, len(values))
	for i, v := range values {
		if v != nil {
			nodes[i] = &TreeNode{Val: v.(int)}
		}
	}
	for i := range nodes {
		if nodes[i] == nil {
			continue
		}
		leftIdx := 2*i + 1
		rightIdx := 2*i + 2
		if leftIdx < len(nodes) {
			nodes[i].Left = nodes[leftIdx]
		}
		if rightIdx < len(nodes) {
			nodes[i].Right = nodes[rightIdx]
		}
	}
	return nodes[0]
}

func main() {
	testCases := []struct {
		desc     string
		values   []interface{}
		expected []int
	}{
		{"一般案例", []interface{}{1, 2, 3, nil, 5, nil, 4}, []int{1, 3, 4}},
		{"空樹", []interface{}{}, []int{}},
		{"單一節點", []interface{}{1}, []int{1}},
		{"陷阱：某層最右邊的節點是左子節點", []interface{}{1, 2, 3, nil, 4}, []int{1, 3, 4}},
		{"只有左子樹，鏈狀", []interface{}{1, 2, nil, 3, nil, nil, nil, 4}, []int{1, 2, 3, 4}},
	}

	for i, tc := range testCases {
		root := buildTree(tc.values)
		got := rightSideView(root)

		status := "PASS"
		if !reflect.DeepEqual(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): values=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.values, got, tc.expected)
	}
}
