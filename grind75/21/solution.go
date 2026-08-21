package main

import "fmt"

/**
 * Definition for a binary tree node.
 */
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func diameterOfBinaryTree(root *TreeNode) int {

	maxDiameter := 0
	var dfs func(node *TreeNode) int
	dfs = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		lD, rD := dfs(node.Left), dfs(node.Right)

		if lD+rD > maxDiameter {
			maxDiameter = lD + rD
		}
		return max(lD, rD) + 1
	}

	dfs(root)

	return maxDiameter
}

// ------- 輔助函式：把 LeetCode 的 level-order 陣列建成樹 -------
// nums 裡用 nil 代表該位置沒有節點，例如 [1,2,3,4,5] 或 [1, nil, 2, nil, nil, 3]

func buildTree(nums []interface{}) *TreeNode {
	if len(nums) == 0 || nums[0] == nil {
		return nil
	}

	root := &TreeNode{Val: nums[0].(int)}
	queue := []*TreeNode{root}
	i := 1

	for len(queue) > 0 && i < len(nums) {
		node := queue[0]
		queue = queue[1:]

		if i < len(nums) {
			if nums[i] != nil {
				node.Left = &TreeNode{Val: nums[i].(int)}
				queue = append(queue, node.Left)
			}
			i++
		}
		if i < len(nums) {
			if nums[i] != nil {
				node.Right = &TreeNode{Val: nums[i].(int)}
				queue = append(queue, node.Right)
			}
			i++
		}
	}

	return root
}

// ------- 測資 -------

type testCase struct {
	nums     []interface{}
	expected int
}

func main() {
	testCases := []testCase{
		{
			nums:     []interface{}{1, 2, 3, 4, 5},
			expected: 3, // 路徑 [4,2,1,3] 或 [5,2,1,3]，經過3條邊
		},
		{
			nums:     []interface{}{1, 2},
			expected: 1, // 只有一條邊
		},
		{
			nums:     []interface{}{1},
			expected: 0, // 單一節點，沒有邊
		},
		{
			nums:     []interface{}{},
			expected: 0, // 空樹
		},
		{
			nums:     []interface{}{1, 2, nil, 3, nil, 4, nil, 5},
			expected: 4, // 一條長鏈：1-2-3-4-5
		},
		{
			nums:     []interface{}{1, 2, nil, 3, 4, nil, nil, 5},
			expected: 3, // 最長路徑 5-3-2-4，不經過root
		},
	}

	for i, tc := range testCases {
		root := buildTree(tc.nums)
		got := diameterOfBinaryTree(root)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s]: nums=%v => got=%d, expected=%d\n",
			i+1, status, tc.nums, got, tc.expected)
	}
}
