package leetcode

func removeDuplicateLetters(s string) string {
	// 紀錄每個字母最後出現的位置
	lastIndex := make(map[byte]int)
	for i := 0; i < len(s); i++ {
		lastIndex[s[i]] = i
	}

	stack := []byte{}              // 單調遞增 stack，作為最終結果
	visited := make(map[byte]bool) // 紀錄是否已加入 stack

	for i := 0; i < len(s); i++ {
		c := s[i]

		// 如果已經加入過 stack，就跳過
		if visited[c] {
			continue
		}

		// 若 stack 不為空且目前字母比 stack 最後的字典序小
		// 且 stack 最後的字母之後還會出現，則可以 pop 出來
		for len(stack) > 0 && c < stack[len(stack)-1] && lastIndex[stack[len(stack)-1]] > i {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			visited[top] = false
		}

		// 將當前字母加進 stack 並標記已使用
		stack = append(stack, c)
		visited[c] = true
	}

	return string(stack)
}
