package _3

type MyQueueR struct {
	inStack  []int
	outStack []int
}

func ConstructorR() MyQueueR {
	var q MyQueueR
	return q
}

func (q *MyQueueR) Push(x int) {
	q.inStack = append(q.inStack, x)
}

func (q *MyQueueR) Pop() int {
	q.check()
	element := q.outStack[len(q.outStack)-1]
	q.outStack = q.outStack[:len(q.outStack)-1]
	return element
}

func (q *MyQueueR) Peek() int {
	q.check()
	return q.outStack[len(q.outStack)-1]
}

func (q *MyQueueR) Empty() bool {
	return len(q.outStack) == 0 && len(q.inStack) == 0
}

func (q *MyQueueR) check() {
	if len(q.outStack) == 0 {
		for len(q.inStack) > 0 {
			q.outStack = append(q.outStack, q.inStack[len(q.inStack)-1])
			q.inStack = q.inStack[:len(q.inStack)-1]
		}
	}
}
