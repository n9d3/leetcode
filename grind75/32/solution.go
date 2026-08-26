package main

import "fmt"

type Node struct {
	Val       int
	Neighbors []*Node
}

func cloneGraph(node *Node) *Node {
	// TODO: 你自己實作
	mp := make(map[*Node]*Node)

	var dfs func(n *Node) *Node
	dfs = func(n *Node) *Node {
		if node == nil {
			return nil
		}
		var clone *Node
		if e, exist := mp[n]; !exist {
			clone = &Node{Val: n.Val} // Neighbors 先留空
			mp[n] = clone
			for _, nb := range n.Neighbors {
				clone.Neighbors = append(clone.Neighbors, dfs(nb))
			}
		} else {
			clone = e
		}
		return clone
	}

	return dfs(node)
}

// 輔助函式：用鄰接表 [][]int 建立圖（index 從 1 開始對應節點值，adjList[i-1] 是節點 i 的鄰居列表）
func buildGraph(adjList [][]int) *Node {
	if len(adjList) == 0 {
		return nil
	}

	nodes := make(map[int]*Node)
	for i := 1; i <= len(adjList); i++ {
		nodes[i] = &Node{Val: i}
	}
	for i, neighbors := range adjList {
		nodeVal := i + 1
		for _, n := range neighbors {
			nodes[nodeVal].Neighbors = append(nodes[nodeVal].Neighbors, nodes[n])
		}
	}
	return nodes[1]
}

// 輔助函式：把圖轉成鄰接表（用來比對結果，並確認是深拷貝而非同一份記憶體）
func graphToAdjList(node *Node) [][]int {
	if node == nil {
		return [][]int{}
	}
	visited := make(map[int][]int)
	nodeMap := make(map[int]*Node)
	var dfs func(n *Node)
	dfs = func(n *Node) {
		if _, ok := visited[n.Val]; ok {
			return
		}
		nodeMap[n.Val] = n
		neighbors := []int{}
		for _, nb := range n.Neighbors {
			neighbors = append(neighbors, nb.Val)
		}
		visited[n.Val] = neighbors
		for _, nb := range n.Neighbors {
			dfs(nb)
		}
	}
	dfs(node)

	maxVal := 0
	for v := range visited {
		if v > maxVal {
			maxVal = v
		}
	}
	result := make([][]int, maxVal)
	for v, neighbors := range visited {
		result[v-1] = neighbors
	}
	return result
}

func main() {
	testCases := []struct {
		desc    string
		adjList [][]int
	}{
		{"一般案例，環狀連接", [][]int{{2, 4}, {1, 3}, {2, 4}, {1, 3}}},
		{"單一節點，無鄰居", [][]int{{}}},
		{"空圖", [][]int{}},
		{"兩個節點互相連接", [][]int{{2}, {1}}},
	}

	for i, tc := range testCases {
		original := buildGraph(tc.adjList)
		cloned := cloneGraph(original)

		clonedAdjList := graphToAdjList(cloned)
		isDeepCopy := original == nil || cloned != original

		status := "PASS"
		if fmt.Sprint(clonedAdjList) != fmt.Sprint(tc.adjList) || !isDeepCopy {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): adjList=%v => clonedAdjList=%v, isDeepCopy=%v\n",
			i+1, status, tc.desc, tc.adjList, clonedAdjList, isDeepCopy)
	}
}
