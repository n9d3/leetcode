package main

func cloneGraphReview(node *Node) *Node {
	mp := make(map[*Node]*Node)

	var dfs func(node *Node) *Node
	dfs = func(node *Node) *Node {
		if node == nil {
			return nil
		}
		var clone *Node
		if v, exist := mp[node]; exist {
			return v
		}
		clone = &Node{Val: node.Val}
		mp[node] = clone
		for _, neighbor := range node.Neighbors {
			clone.Neighbors = append(clone.Neighbors, dfs(neighbor))
		}

		return clone
	}

	return dfs(node)
}
