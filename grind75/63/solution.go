package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func kthSmallest(root *TreeNode, k int) int {
	// TODO: 你自己實作

	var result []int
	var dfs func(node *TreeNode)
	dfs = func(node *TreeNode) {
		if len(result) == k {
			return
		}
		if node == nil {
			return
		}
		dfs(node.Left)
		if len(result) == k {
			return
		}
		result = append(result, node.Val)
		if len(result) == k {
			return
		}
		dfs(node.Right)
	}

	dfs(root)
	return result[k-1]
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
		k        int
		expected int
	}{
		{"一般案例", []interface{}{3, 1, 4, nil, 2}, 1, 1},
		{"較大k值", []interface{}{5, 3, 6, 2, 4, nil, nil, 1}, 3, 3},
		{"單一節點", []interface{}{1}, 1, 1},
		{"k等於節點總數，取最大值", []interface{}{5, 3, 6, 2, 4, nil, nil, 1}, 6, 6},
	}

	for i, tc := range testCases {
		root := buildTree(tc.values)
		got := kthSmallest(root, tc.k)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): k=%d => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.k, got, tc.expected)
	}
}
