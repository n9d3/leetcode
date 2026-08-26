package _7

func isAnagramReview(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	freq := [26]int{}

	for _, c := range s {
		freq[c-'a']++
	}

	for _, c := range t {
		freq[c-'a']--
	}

	for _, f := range freq {
		if f != 0 {
			return false
		}
	}

	return true
}
