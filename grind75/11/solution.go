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

func isBalanced(root *TreeNode) bool {
	// TODO: 你自己實作

	var height func(node *TreeNode) int
	height = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		leftHeight := height(node.Left)
		if leftHeight == -1 {
			return -1
		}
		rightHeight := height(node.Right)
		if rightHeight == -1 {
			return -1
		}

		if math.Abs(float64(leftHeight)-float64(rightHeight)) > 1 {
			return -1
		} else {
			return max(leftHeight, rightHeight) + 1
		}
	}

	if height(root) == -1 {
		return false
	} else {
		return true
	}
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
		name     string
		values   []interface{}
		expected bool
	}{
		{
			name:     "範例 1：平衡樹",
			values:   []interface{}{3, 9, 20, nil, nil, 15, 7},
			expected: true,
		},
		{
			name:     "範例 2：不平衡（左子樹比右子樹深超過 1）",
			values:   []interface{}{1, 2, 2, 3, 3, nil, nil, 4, 4},
			expected: false,
		},
		{
			name:     "範例 3：空樹",
			values:   []interface{}{},
			expected: true,
		},
		{
			name:     "範例 4：單一節點",
			values:   []interface{}{1},
			expected: true,
		},
		{
			name:     "範例 5：不平衡藏在深層節點（root 本身平衡，但子樹不平衡）",
			values:   []interface{}{1, 2, nil, 3, nil, nil, nil, 4},
			expected: false,
		},
	}

	for _, tc := range testCases {
		root := buildTree(tc.values)
		result := isBalanced(root)

		status := "PASS"
		if result != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("[%s] %s\n", status, tc.name)
		fmt.Printf("  預期: %v, 實際: %v\n\n", tc.expected, result)
	}
}
