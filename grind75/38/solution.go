package main

import "fmt"

type MinStack struct {
	// TODO: 你自己設計欄位
	stack    []int
	minStack []int
}

func Constructor() MinStack {
	// TODO: 你自己設計欄位
	var stack MinStack
	return stack
}

func (s *MinStack) Push(val int) {
	// TODO: 你自己實作
	s.stack = append(s.stack, val)
	if len(s.minStack) == 0 {
		s.minStack = append(s.minStack, val)
	} else {
		s.minStack = append(s.minStack, min(s.minStack[len(s.minStack)-1], val))
	}
}

func (s *MinStack) Pop() {
	// TODO: 你自己實作
	s.stack = s.stack[:len(s.stack)-1]
	s.minStack = s.minStack[:len(s.minStack)-1]
}

func (s *MinStack) Top() int {
	// TODO: 你自己實作
	return s.stack[len(s.stack)-1]
}

func (s *MinStack) GetMin() int {
	// TODO: 你自己實作
	return s.minStack[len(s.minStack)-1]
}

func main() {
	type op struct {
		desc     string
		action   string // "Push", "Pop", "Top", "GetMin"
		arg      int
		expected int // 只有 Top / GetMin 需要看這個
	}

	testCases := []struct {
		desc string
		ops  []op
	}{
		{
			desc: "一般案例，LeetCode 官方範例",
			ops: []op{
				{"push -2", "Push", -2, 0},
				{"push 0", "Push", 0, 0},
				{"push -3", "Push", -3, 0},
				{"getMin 應為 -3", "GetMin", 0, -3},
				{"pop", "Pop", 0, 0},
				{"top 應為 0", "Top", 0, 0},
				{"getMin 應為 -2", "GetMin", 0, -2},
			},
		},
		{
			desc: "最小值重複出現，pop 後最小值不能消失",
			ops: []op{
				{"push 5", "Push", 5, 0},
				{"push 1", "Push", 1, 0},
				{"push 1", "Push", 1, 0},
				{"getMin 應為 1", "GetMin", 0, 1},
				{"pop（移除一個1）", "Pop", 0, 0},
				{"getMin 仍應為 1（還有一個1）", "GetMin", 0, 1},
				{"pop（移除最後一個1）", "Pop", 0, 0},
				{"getMin 應為 5", "GetMin", 0, 5},
			},
		},
		{
			desc: "只有一個元素",
			ops: []op{
				{"push 42", "Push", 42, 0},
				{"top 應為 42", "Top", 0, 42},
				{"getMin 應為 42", "GetMin", 0, 42},
			},
		},
	}

	for i, tc := range testCases {
		s := Constructor()
		fmt.Printf("Case %d (%s):\n", i+1, tc.desc)
		for _, o := range tc.ops {
			switch o.action {
			case "Push":
				s.Push(o.arg)
				fmt.Printf("  %s: Push(%d)\n", o.desc, o.arg)
			case "Pop":
				s.Pop()
				fmt.Printf("  %s: Pop()\n", o.desc)
			case "Top":
				got := s.Top()
				status := "PASS"
				if got != o.expected {
					status = "FAIL"
				}
				fmt.Printf("  [%s] %s: Top() => got=%d, expected=%d\n", status, o.desc, got, o.expected)
			case "GetMin":
				got := s.GetMin()
				status := "PASS"
				if got != o.expected {
					status = "FAIL"
				}
				fmt.Printf("  [%s] %s: GetMin() => got=%d, expected=%d\n", status, o.desc, got, o.expected)
			}
		}
	}
}
