package _7

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	freq := [26]int{}

	for _, ch := range s {
		freq[ch-'a']++
	}

	for _, ch := range t {
		freq[ch-'a']--
		if freq[ch-'a'] == -1 {
			return false
		}
	}

	for _, f := range freq {
		if f != 0 {
			return false
		}
	}

	return true
}
