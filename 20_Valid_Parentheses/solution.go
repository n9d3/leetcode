package leetcode

func isValid(s string) bool {

	dic := map[string]string{
		")": "(",
		"]": "[",
		"}": "{",
	}

	if len(s)%2 != 0 {
		return false
	}

	var result []string

	for x := 0; x < len(s); x++ {
		c := string(s[x])
		if v, exist := dic[c]; !exist {
			result = append(result, c)
		} else {
			if len(result) == 0 || result[len(result)-1] != v {
				return false
			} else {
				result = result[:len(result)-1]
			}
		}
	}

	return len(result) == 0
}
