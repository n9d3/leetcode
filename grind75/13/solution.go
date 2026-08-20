package _3

type MyQueue struct {
	inStack  []int // 只負責接收 push
	outStack []int // 當 outStack 空時才搬運，搬運時會 清空 inStack
}

func Constructor() MyQueue {
	var q MyQueue
	return q
}

func (q *MyQueue) Push(x int) {
	q.inStack = append(q.inStack, x)
}

func (q *MyQueue) Pop() int {
	q.check()
	element := q.outStack[len(q.outStack)-1]
	q.outStack = q.outStack[:len(q.outStack)-1]
	return element
}

func (q *MyQueue) Peek() int {
	q.check()
	return q.outStack[len(q.outStack)-1]
}

func (q *MyQueue) Empty() bool {
	return len(q.outStack) == 0 && len(q.inStack) == 0
}

func (q *MyQueue) check() {
	if len(q.outStack) == 0 {
		for len(q.inStack) > 0 {
			q.outStack = append(q.outStack, q.inStack[len(q.inStack)-1])
			q.inStack = q.inStack[:len(q.inStack)-1]
		}
	}
}

/**
 * Your MyQueue object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param_2 := obj.Pop();
 * param_3 := obj.Peek();
 * param_4 := obj.Empty();
 */
