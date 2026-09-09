package main

import "fmt"

type Node struct {
	key, val   int
	prev, next *Node
}

type LRUCache struct {
	cap        int
	cache      map[int]*Node
	head, tail *Node // 頭尾都有節點，簡化邊界條件
}

func Constructor(capacity int) LRUCache {
	head, tail := &Node{}, &Node{}
	head.next = tail
	tail.prev = head
	return LRUCache{cap: capacity, cache: make(map[int]*Node), head: head, tail: tail}
}

func (c *LRUCache) Get(key int) int {
	// TODO: 你自己實作
	if n, exist := c.cache[key]; exist {
		c.moveToFront(n)
		return n.val
	}
	return -1
}

func (c *LRUCache) Put(key int, value int) {
	// TODO: 你自己實作
	if n, exist := c.cache[key]; exist {
		n.val = value
		c.moveToFront(n)
	} else {
		n = &Node{key: key, val: value, prev: nil, next: nil}
		c.cache[key] = n
		c.addToFront(n)
		if len(c.cache) > c.cap {
			removed := c.removeLast()
			delete(c.cache, removed.key)
		}
	}
}

func (c *LRUCache) remove(n *Node) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *LRUCache) addToFront(n *Node) {
	n.next = c.head.next
	n.prev = c.head
	c.head.next.prev = n
	c.head.next = n
}

func (c *LRUCache) moveToFront(n *Node) {
	c.remove(n)
	c.addToFront(n)
}

func (c *LRUCache) removeLast() *Node {
	n := c.tail.prev
	c.remove(n)
	return n
}

func main() {
	type op struct {
		desc     string
		action   string // "Get", "Put"
		key      int
		value    int
		expected int // 只有 Get 需要看這個
	}

	testCases := []struct {
		desc     string
		capacity int
		ops      []op
	}{
		{
			desc:     "一般案例，LeetCode官方範例",
			capacity: 2,
			ops: []op{
				{"put 1/1", "Put", 1, 1, 0},
				{"put 2/2", "Put", 2, 2, 0},
				{"get 1 應為1", "Get", 1, 0, 1},
				{"put 3/3 (容量滿,淘汰最久沒用的key=2)", "Put", 3, 3, 0},
				{"get 2 應為-1(已被淘汰)", "Get", 2, 0, -1},
				{"put 4/4 (淘汰key=1,因為1剛被get過,反而key=3更久沒動?)", "Put", 4, 4, 0},
				{"get 1 應為-1(已被淘汰)", "Get", 1, 0, -1},
				{"get 3 應為3", "Get", 3, 0, 3},
				{"get 4 應為4", "Get", 4, 0, 4},
			},
		},
		{
			desc:     "更新已存在的key，也算是使用過",
			capacity: 2,
			ops: []op{
				{"put 1/1", "Put", 1, 1, 0},
				{"put 2/2", "Put", 2, 2, 0},
				{"put 1/10 (更新key1的值,同時算使用過)", "Put", 1, 10, 0},
				{"put 3/3 (容量滿,淘汰最久沒用的key=2)", "Put", 3, 3, 0},
				{"get 2 應為-1", "Get", 2, 0, -1},
				{"get 1 應為10", "Get", 1, 0, 10},
			},
		},
		{
			desc:     "容量為1",
			capacity: 1,
			ops: []op{
				{"put 1/1", "Put", 1, 1, 0},
				{"get 1 應為1", "Get", 1, 0, 1},
				{"put 2/2 (淘汰key=1)", "Put", 2, 2, 0},
				{"get 1 應為-1", "Get", 1, 0, -1},
				{"get 2 應為2", "Get", 2, 0, 2},
			},
		},
	}

	for i, tc := range testCases {
		c := Constructor(tc.capacity)
		fmt.Printf("Case %d (%s):\n", i+1, tc.desc)
		for _, o := range tc.ops {
			switch o.action {
			case "Put":
				c.Put(o.key, o.value)
				fmt.Printf("  %s: Put(%d,%d)\n", o.desc, o.key, o.value)
			case "Get":
				got := c.Get(o.key)
				status := "PASS"
				if got != o.expected {
					status = "FAIL"
				}
				fmt.Printf("  [%s] %s: Get(%d) => got=%d, expected=%d\n", status, o.desc, o.key, got, o.expected)
			}
		}
	}
}
