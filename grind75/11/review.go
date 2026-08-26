package main

import "math"

func isBalancedReview(root *TreeNode) bool {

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

	return height(root) != -1

}
