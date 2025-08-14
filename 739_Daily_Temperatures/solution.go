package leetcode

func dailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	answer := make([]int, n)
	stack := []int{} // stack 存的是 index

	for i := n - 1; i >= 0; i-- {
		// 當前溫度
		current := temperatures[i]

		// 把 stack 裡面小於等於當前溫度的都 pop 掉
		for len(stack) > 0 && temperatures[stack[len(stack)-1]] <= current {
			stack = stack[:len(stack)-1]
		}

		// 如果 stack 裡面還有東西，代表找到下一個更熱的日子
		if len(stack) > 0 {
			answer[i] = stack[len(stack)-1] - i
		} else {
			answer[i] = 0 // 沒有更熱的日子
		}

		// 把當前 index 推入 stack
		stack = append(stack, i)
	}

	return answer
}
