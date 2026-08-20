package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// 遞迴
func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	// TODO: 你自己實作

	if root.Val > p.Val && root.Val > q.Val {
		return lowestCommonAncestor(root.Left, p, q)
	} else if root.Val < p.Val && root.Val < q.Val {
		return lowestCommonAncestor(root.Right, p, q)
	} else {
		return root
	}
}

// 迭代
func lowestCommonAncestor2(root, p, q *TreeNode) *TreeNode {
	node := root
	for {
		if node.Val > p.Val && node.Val > q.Val {
			node = node.Left
		} else if node.Val < p.Val && node.Val < q.Val {
			node = node.Right
		} else {
			return node
		}
	}
}

// 輔助函式：從 slice 建立 BST（level-order，nil 用 nil 代表）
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

// 輔助函式：在樹裡找到值為 val 的節點（測資用，方便取得 p, q 的指標）
func findNode(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return nil
	}
	if root.Val == val {
		return root
	}
	if val < root.Val {
		return findNode(root.Left, val)
	}
	return findNode(root.Right, val)
}

func main() {
	testCases := []struct {
		name     string
		values   []interface{}
		pVal     int
		qVal     int
		expected int
	}{
		{
			name:     "範例 1：LCA 是中間節點",
			values:   []interface{}{6, 2, 8, 0, 4, 7, 9, nil, nil, 3, 5},
			pVal:     2,
			qVal:     8,
			expected: 6,
		},
		{
			name:     "範例 2：其中一個節點是另一個的祖先",
			values:   []interface{}{6, 2, 8, 0, 4, 7, 9, nil, nil, 3, 5},
			pVal:     2,
			qVal:     4,
			expected: 2,
		},
		{
			name:     "範例 3：兩節點都在左子樹",
			values:   []interface{}{6, 2, 8, 0, 4, 7, 9, nil, nil, 3, 5},
			pVal:     3,
			qVal:     5,
			expected: 4,
		},
		{
			name:     "範例 4：兩節點都在右子樹",
			values:   []interface{}{6, 2, 8, 0, 4, 7, 9, nil, nil, 3, 5},
			pVal:     7,
			qVal:     9,
			expected: 8,
		},
	}

	for _, tc := range testCases {
		root := buildTree(tc.values)
		p := findNode(root, tc.pVal)
		q := findNode(root, tc.qVal)

		result := lowestCommonAncestor(root, p, q)

		status := "PASS"
		var resultVal interface{} = nil
		if result != nil {
			resultVal = result.Val
			if result.Val != tc.expected {
				status = "FAIL"
			}
		} else {
			status = "FAIL"
		}

		fmt.Printf("[%s] %s\n", status, tc.name)
		fmt.Printf("  p=%d, q=%d, 預期=%d, 實際=%v\n\n", tc.pVal, tc.qVal, tc.expected, resultVal)
	}
}
