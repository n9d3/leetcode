package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(preorder []int, inorder []int) *TreeNode {
	// TODO: 你自己實作
	inMap := make(map[int]int, len(inorder))
	for index, val := range inorder {
		inMap[val] = index
	}

	var build func(preStart, preEnd, inStart, inEnd int) *TreeNode
	build = func(preStart, preEnd, inStart, inEnd int) *TreeNode {
		if preStart > preEnd {
			return nil
		}
		node := &TreeNode{}
		root := preorder[preStart]
		node.Val = root

		leftSize := inMap[root] - inStart

		node.Left = build(preStart+1, preStart+leftSize, inStart, inMap[root]-1)
		node.Right = build(preStart+leftSize+1, preEnd, inMap[root]+1, inEnd)

		return node
	}

	return build(0, len(preorder)-1, 0, len(inorder)-1)
}

// 輔助函式：把樹轉成level-order slice方便比對（nil用特殊值-999代表,方便比較）
func treeToSlice(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}
	var result []int
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if node == nil {
			result = append(result, -999)
			continue
		}
		result = append(result, node.Val)
		queue = append(queue, node.Left, node.Right)
	}
	for len(result) > 0 && result[len(result)-1] == -999 {
		result = result[:len(result)-1]
	}
	return result
}

func main() {
	testCases := []struct {
		desc     string
		preorder []int
		inorder  []int
		expected []int
	}{
		{
			desc:     "一般案例",
			preorder: []int{3, 9, 20, 15, 7},
			inorder:  []int{9, 3, 15, 20, 7},
			expected: []int{3, 9, 20, -999, -999, 15, 7},
		},
		{
			desc:     "單一節點",
			preorder: []int{1},
			inorder:  []int{1},
			expected: []int{1},
		},
		{
			desc:     "只有左子樹，鏈狀",
			preorder: []int{3, 2, 1},
			inorder:  []int{1, 2, 3},
			expected: []int{3, 2, -999, 1},
		},
		{
			desc:     "只有右子樹，鏈狀",
			preorder: []int{1, 2, 3},
			inorder:  []int{1, 2, 3},
			expected: []int{1, -999, 2, -999, 3},
		},
	}

	for i, tc := range testCases {
		root := buildTree(tc.preorder, tc.inorder)
		got := treeToSlice(root)

		status := "PASS"
		if fmt.Sprint(got) != fmt.Sprint(tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): preorder=%v, inorder=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.preorder, tc.inorder, got, tc.expected)
	}
}
