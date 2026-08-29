package main

func diameterOfBinaryTreeReview(root *TreeNode) int {

	var maxDiameter int
	var dfs func(node *TreeNode) int
	dfs = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		var left, right int
		if node.Left != nil {
			left = dfs(node.Left)
		}
		if node.Right != nil {
			right = dfs(node.Right)
		}
		if left+right > maxDiameter {
			maxDiameter = left + right
		}

		return max(left, right) + 1

	}

	return dfs(root)
}
