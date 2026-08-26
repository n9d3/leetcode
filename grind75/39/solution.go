package main

import (
	"fmt"
	"math"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func isValidBST(root *TreeNode) bool {
	// TODO: 你自己實作

	var dfs func(node *TreeNode, l, h int) bool
	dfs = func(node *TreeNode, l, h int) bool {
		if node == nil {
			return true
		}
		if node.Val <= l || node.Val >= h {
			return false
		} else {
			return dfs(node.Left, l, node.Val) && dfs(node.Right, node.Val, h)
		}
	}

	return dfs(root, math.MinInt, math.MaxInt)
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
		expected bool
	}{
		{"合法的BST", []interface{}{2, 1, 3}, true},
		{"不合法，右子樹有比root小的值", []interface{}{5, 1, 4, nil, nil, 3, 6}, false},
		{"單一節點", []interface{}{1}, true},
		{"陷阱：局部看起來合法，但違反整體BST性質", []interface{}{5, 4, 6, nil, nil, 3, 7}, false},
		{"含負數與較大範圍", []interface{}{10, 5, 15, nil, nil, 6, 20}, false},
		{"空樹", []interface{}{}, true},
	}

	for i, tc := range testCases {
		root := buildTree(tc.values)
		got := isValidBST(root)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): values=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.values, got, tc.expected)
	}
}
