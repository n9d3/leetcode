package _2

func isValidReview(s string) bool {
	mp := map[string]string{
		")": "(",
		"]": "[",
		"}": "{",
	}

	if len(s)%2 != 0 {
		return false
	}

	var stack []string
	for _, c := range s {
		if v, exist := mp[string(c)]; exist {
			if len(stack) == 0 || v != stack[len(stack)-1] {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, string(c))
		}
	}

	return len(stack) == 0
}
