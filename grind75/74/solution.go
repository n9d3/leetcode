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
	queue := []*TreeNode{root}
	layer := float64(0)
	for len(queue) > 0 {
		layerSize := len(queue)
		for i := 0; i < layerSize; i++ {
			if sb.Len() != 0 {
				sb.WriteString(",")
			}
			node := queue[i]
			if node != nil {
				sb.WriteString(strconv.Itoa(node.Val))
				queue = append(queue, node.Left)
				queue = append(queue, node.Right)
			} else {
				sb.WriteString("null")
			}
		}
		layer++
		queue = queue[layerSize:]
	}

	return sb.String()
}

func (c *Codec) deserialize(data string) *TreeNode {
	// TODO: 你自己實作
	tree := strings.Split(data, ",")
	rootVal, err := strconv.Atoi(tree[0])
	if err != nil {
		return nil
	}
	root := &TreeNode{
		Val: rootVal,
	}

	idx := 1
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		layerSize := len(queue)
		for i := 0; i < layerSize; i++ {
			node := queue[i]
			left := tree[idx]
			if tree[idx] == "null" {
				node.Left = nil
			} else {
				val, _ := strconv.Atoi(left)
				node.Left = &TreeNode{Val: val}
				queue = append(queue, node.Left)
			}
			idx++
			right := tree[idx]
			if tree[idx] == "null" {
				node.Right = nil
			} else {
				val, _ := strconv.Atoi(right)
				node.Right = &TreeNode{Val: val}
				queue = append(queue, node.Right)
			}
			idx++
		}
		queue = queue[layerSize:]
	}

	return root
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
