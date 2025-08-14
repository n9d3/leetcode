package leetcode

type MyStack struct {
	q1 []int
	q2 []int
}

func Constructor() MyStack {
	var s MyStack
	return s
}

func (s *MyStack) Push(x int) {
	s.q2 = append(s.q2, x)
	for _, i := range s.q1 {
		s.q2 = append(s.q2, i)
	}

	// 清空原本的 q1，避免留下舊資料
	s.q1, s.q2 = s.q2, nil
}

func (s *MyStack) Pop() int {
	top := s.q1[0]
	s.q1 = s.q1[1:]
	return top
}

func (s *MyStack) Top() int {
	return s.q1[0]
}

func (s *MyStack) Empty() bool {
	return len(s.q1) == 0
}
