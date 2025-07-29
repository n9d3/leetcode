package leetcode

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	freq := make(map[rune]int)

	for _, ch := range s {
		freq[ch]++
	}
	for _, ch := range t {
		freq[ch]--
		if freq[ch] < 0 { // 提前結束
			return false
		}
	}

	for _, v := range freq {
		if v != 0 {
			return false
		}
	}
	return true
}
