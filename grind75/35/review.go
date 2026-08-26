package main

type TrieR struct {
	isWord   bool
	children [26]*TrieR
}

func ConstructorR() TrieR {
	return TrieR{}
}

func (t *TrieR) Insert(word string) {
	node := t
	for _, c := range word {
		letter := c - 'a'
		if node.children[letter] == nil {
			node.children[letter] = &TrieR{}
		}
		node = node.children[letter]
	}
	node.isWord = true
}

func (t *TrieR) Search(word string) bool {
	node := t
	for _, c := range word {
		letter := c - 'a'
		if node.children[letter] == nil {
			return false
		}
		node = node.children[letter]
	}

	return node.isWord
}

func (t *TrieR) StartsWith(prefix string) bool {
	node := t
	for _, c := range prefix {
		letter := c - 'a'
		if node.children[letter] == nil {
			return false
		}
		node = node.children[letter]
	}

	return true
}
