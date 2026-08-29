package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	// TODO: 你自己實作

	var dfs func(node *TreeNode) *TreeNode
	dfs = func(node *TreeNode) *TreeNode {
		if node == nil {
			return nil
		}
		if node == p || node == q {
			return node
		}
		left := dfs(node.Left)
		right := dfs(node.Right)
		if left != nil && right != nil {
			return node
		} else if left == nil {
			return right
		} else {
			return left
		}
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

// 輔助函式：在樹裡找到值為 val 的節點（測資用，DFS 搜尋，非BST無法用大小比較）
func findNode(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return nil
	}
	if root.Val == val {
		return root
	}
	if n := findNode(root.Left, val); n != nil {
		return n
	}
	return findNode(root.Right, val)
}

func main() {
	testCases := []struct {
		desc     string
		values   []interface{}
		pVal     int
		qVal     int
		expected int
	}{
		{
			desc:     "一般案例：p,q分別在左右子樹",
			values:   []interface{}{3, 5, 1, 6, 2, 0, 8, nil, nil, 7, 4},
			pVal:     5,
			qVal:     1,
			expected: 3,
		},
		{
			desc:     "其中一個是另一個的祖先",
			values:   []interface{}{3, 5, 1, 6, 2, 0, 8, nil, nil, 7, 4},
			pVal:     5,
			qVal:     4,
			expected: 5,
		},
		{
			desc:     "兩節點都在同一子樹深處",
			values:   []interface{}{3, 5, 1, 6, 2, 0, 8, nil, nil, 7, 4},
			pVal:     7,
			qVal:     4,
			expected: 2,
		},
		{
			desc:     "p是root",
			values:   []interface{}{3, 5, 1},
			pVal:     3,
			qVal:     1,
			expected: 3,
		},
	}

	for i, tc := range testCases {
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

		fmt.Printf("Case %d [%s] (%s): p=%d, q=%d => got=%v, expected=%d\n",
			i+1, status, tc.desc, tc.pVal, tc.qVal, resultVal, tc.expected)
	}
}
