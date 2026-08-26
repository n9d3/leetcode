package main

import "fmt"

type Trie struct {
	// TODO: 你自己設計欄位
	isWord   bool
	children [26]*Trie
}

func Constructor() Trie {
	// TODO: 你自己實作
	return Trie{}
}

func (t *Trie) Insert(word string) {
	// TODO: 你自己實作
	node := t
	for _, letter := range word {
		index := letter - 'a'
		if node.children[index] == nil {
			node.children[index] = &Trie{}
		}
		node = node.children[index]
	}
	node.isWord = true

}

func (t *Trie) Search(word string) bool {
	// TODO: 你自己實作
	node := t
	for _, letter := range word {
		index := letter - 'a'
		if node.children[index] == nil {
			return false
		}
		node = node.children[index]
	}
	return node.isWord
}

func (t *Trie) StartsWith(prefix string) bool {
	// TODO: 你自己實作
	node := t
	for _, letter := range prefix {
		index := letter - 'a'
		if node.children[index] == nil {
			return false
		}
		node = node.children[index]
	}
	return true
}

func main() {
	type op struct {
		desc     string
		action   string // "Insert", "Search", "StartsWith"
		arg      string
		expected bool // 只有 Search / StartsWith 需要看這個
	}

	testCases := []struct {
		desc string
		ops  []op
	}{
		{
			desc: "一般案例：insert apple，search apple/app，startsWith app",
			ops: []op{
				{"insert apple", "Insert", "apple", false},
				{"search apple 應為 true", "Search", "apple", true},
				{"search app 應為 false（只是前綴，不是完整單字）", "Search", "app", false},
				{"startsWith app 應為 true", "StartsWith", "app", true},
				{"insert app", "Insert", "app", false},
				{"search app 應為 true（現在已插入完整單字）", "Search", "app", true},
			},
		},
		{
			desc: "空字串",
			ops: []op{
				{"insert 空字串", "Insert", "", false},
				{"search 空字串 應為 true", "Search", "", true},
			},
		},
		{
			desc: "search 不存在的單字",
			ops: []op{
				{"insert cat", "Insert", "cat", false},
				{"search dog 應為 false", "Search", "dog", false},
				{"startsWith ca 應為 true", "StartsWith", "ca", true},
				{"startsWith do 應為 false", "StartsWith", "do", false},
			},
		},
	}

	for i, tc := range testCases {
		trie := Constructor()
		fmt.Printf("Case %d (%s):\n", i+1, tc.desc)
		for _, o := range tc.ops {
			switch o.action {
			case "Insert":
				trie.Insert(o.arg)
				fmt.Printf("  %s: Insert(%q)\n", o.desc, o.arg)
			case "Search":
				got := trie.Search(o.arg)
				status := "PASS"
				if got != o.expected {
					status = "FAIL"
				}
				fmt.Printf("  [%s] %s: Search(%q) => got=%v, expected=%v\n", status, o.desc, o.arg, got, o.expected)
			case "StartsWith":
				got := trie.StartsWith(o.arg)
				status := "PASS"
				if got != o.expected {
					status = "FAIL"
				}
				fmt.Printf("  [%s] %s: StartsWith(%q) => got=%v, expected=%v\n", status, o.desc, o.arg, got, o.expected)
			}
		}
	}
}
