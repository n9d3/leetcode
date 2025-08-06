package leetcode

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
	q.shiftStacks()
	element := q.outStack[len(q.outStack)-1]
	q.outStack = q.outStack[:len(q.outStack)-1]
	return element
}

func (q *MyQueue) Peek() int {
	q.shiftStacks()
	return q.outStack[len(q.outStack)-1]
}

func (q *MyQueue) Empty() bool {
	return len(q.outStack) == 0 && len(q.inStack) == 0
}

func (q *MyQueue) shiftStacks() {
	if len(q.outStack) == 0 {
		for len(q.inStack) > 0 {
			n := len(q.inStack)
			top := q.inStack[n-1]
			q.inStack = q.inStack[:n-1]
			q.outStack = append(q.outStack, top)
		}
	}
}
