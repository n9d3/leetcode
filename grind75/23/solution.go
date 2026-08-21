package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func maxDepth(root *TreeNode) int {
	// TODO: 你自己實作
	var dfs func(node *TreeNode) int

	dfs = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		l, r := dfs(node.Left), dfs(node.Right)

		return max(l, r) + 1
	}

	return dfs(root)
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
		expected int
	}{
		{"一般案例", []interface{}{3, 9, 20, nil, nil, 15, 7}, 3},
		{"單邊鏈狀", []interface{}{1, nil, 2, nil, nil, nil, 3}, 3},
		{"空樹", []interface{}{}, 0},
		{"單一節點", []interface{}{1}, 1},
		{"左斜鏈狀", []interface{}{1, 2, nil, 3, nil, nil, nil, 4}, 4},
	}

	for i, tc := range testCases {
		root := buildTree(tc.values)
		got := maxDepth(root)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): values=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.values, got, tc.expected)
	}
}
