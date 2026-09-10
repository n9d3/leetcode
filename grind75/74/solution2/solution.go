package main

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

type Codec struct{}

func Constructor() Codec {
	return Codec{}
}

func (c *Codec) serialize(root *TreeNode) string {
	// TODO: 你自己實作
	var sb strings.Builder
	var dfs func(node *TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			sb.WriteString("null,")
			return
		}
		sb.WriteString(strconv.Itoa(node.Val))
		sb.WriteString(",")
		dfs(node.Left)
		dfs(node.Right)
		return
	}

	dfs(root)
	return sb.String()
}

func (c *Codec) deserialize(data string) *TreeNode {
	// TODO: 你自己實作
	tree := strings.Split(data, ",")
	if tree[0] == "null" {
		return nil
	}

	var idx int
	var dfs func() *TreeNode
	dfs = func() *TreeNode {
		for idx < len(tree) {
			if tree[idx] == "null" {
				idx++
				return nil
			} else {
				val, _ := strconv.Atoi(tree[idx])
				node := &TreeNode{Val: val}
				idx++
				node.Left = dfs()
				node.Right = dfs()
				return node
			}
		}
		return nil
	}

	return dfs()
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
	for len(result) > 0 && result[len(result)-1] == nil {
		result = result[:len(result)-1]
	}
	return result
}

func main() {
	testCases := []struct {
		desc   string
		values []interface{}
	}{
		{"一般案例", []interface{}{1, 2, 3, nil, nil, 4, 5}},
		{"空樹", []interface{}{}},
		{"單一節點", []interface{}{1}},
		{"只有左子樹，鏈狀", []interface{}{1, 2, nil, 3, nil, nil, nil, 4}},
		{"含負數", []interface{}{-1, -2, -3}},
	}

	for i, tc := range testCases {
		root := buildTree(tc.values)
		codec := Constructor()
		serialized := codec.serialize(root)
		deserialized := codec.deserialize(serialized)
		got := treeToSlice(deserialized)
		expected := treeToSlice(root)

		status := "PASS"
		if !reflect.DeepEqual(got, expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): serialized=%q => reconstructed=%v, expected=%v\n",
			i+1, status, tc.desc, serialized, got, expected)
	}
}
