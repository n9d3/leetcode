package main

import "fmt"

// TreeNode 定義
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// TODO: 你自己實作這個函式
func invertTreeBFS(root *TreeNode) *TreeNode {
	// 提示方向（不是答案）：
	// 1. 這題可以用遞迴（DFS）或用 Queue 做 BFS 來解
	// 2. 想想 base case：root 是 nil 的時候該回傳什麼？
	// 3. 想想「翻轉」的本質：對每個節點來說，是不是只要交換它的 Left 跟 Right？
	// 4. 交換完之後，子樹要不要也做一樣的事情？

	if root == nil {
		return nil
	}

	queue := []*TreeNode{root} // 先把根節點放進 queue

	for len(queue) > 0 {
		node := queue[0]  // 取出 queue 最前面的節點
		queue = queue[1:] // 從 queue 移除它

		// 這裡做「處理這個節點」的事情

		temp := node.Right
		node.Right = node.Left
		node.Left = temp

		if node.Left != nil {
			queue = append(queue, node.Left) // 把子節點放到 queue 尾端，等之後處理
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}

	return root
}

func invertTree(root *TreeNode) *TreeNode {

	if root == nil {
		return nil
	}

	temp := root.Right
	root.Right = root.Left
	root.Left = temp

	invertTree(root.Left)  // 先往左走到底
	invertTree(root.Right) // 再往右走到底

	return root
}

// 輔助函式：從 slice 建立二元樹（用 level-order，nil 用 -1 代表，方便你自己造測資）
// 例如 []int{4, 2, 7, 1, 3, 6, 9} 建出：
//
//	    4
//	   / \
//	  2   7
//	 / \ / \
//	1  3 6  9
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

// 輔助函式：把樹轉成 level-order slice 方便印出比對結果
func treeToSlice(root *TreeNode) []interface{} {
	if root == nil {
		return []interface{}{}
	}

	var result []interface{}
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node == nil {
			result = append(result, nil)
			continue
		}

		result = append(result, node.Val)
		queue = append(queue, node.Left, node.Right)
	}

	// 去掉尾端多餘的 nil，讓輸出乾淨一點
	for len(result) > 0 && result[len(result)-1] == nil {
		result = result[:len(result)-1]
	}

	return result
}

func main() {
	testCases := []struct {
		name  string
		input []interface{}
	}{
		{"範例 1", []interface{}{4, 2, 7, 1, 3, 6, 9}},
		{"範例 2", []interface{}{2, 1, 3}},
		{"空樹", []interface{}{}},
		{"單一節點", []interface{}{1}},
	}

	for _, tc := range testCases {
		root := buildTree(tc.input)
		result := invertTree(root)
		fmt.Printf("[%s] 輸入: %v\n", tc.name, tc.input)
		fmt.Printf("[%s] 輸出: %v\n\n", tc.name, treeToSlice(result))
	}
}
