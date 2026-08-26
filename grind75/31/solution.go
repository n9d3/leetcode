package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func levelOrder(root *TreeNode) [][]int {
	// TODO: 你自己實作
	if root == nil {
		return nil
	}
	var result [][]int
	queue := []*TreeNode{root} // 先把根節點放進 queue

	for len(queue) > 0 {

		levelSize := len(queue) // 這一層有幾個節點，Queue 現在的長度就是答案
		level := make([]int, 0, levelSize)

		for x := 0; x < levelSize; x++ {
			node := queue[0]
			queue = queue[1:]
			level = append(level, node.Val)
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		result = append(result, level)
	}

	return result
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
		expected [][]int
	}{
		{"一般案例", []interface{}{3, 9, 20, nil, nil, 15, 7}, [][]int{{3}, {9, 20}, {15, 7}}},
		{"空樹", []interface{}{}, [][]int{}},
		{"單一節點", []interface{}{1}, [][]int{{1}}},
		{"只有左子樹，鏈狀", []interface{}{1, 2, nil, 3, nil, nil, nil, 4}, [][]int{{1}, {2}, {3}, {4}}},
		{"不平衡，某層節點數不同", []interface{}{1, 2, 3, 4, nil, nil, 5}, [][]int{{1}, {2, 3}, {4, 5}}},
	}

	for i, tc := range testCases {
		root := buildTree(tc.values)
		got := levelOrder(root)

		status := "PASS"
		if fmt.Sprint(got) != fmt.Sprint(tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): values=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.values, got, tc.expected)
	}
}
