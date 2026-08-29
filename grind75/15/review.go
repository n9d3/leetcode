package _5

func canConstructReview(ransomNote string, magazine string) bool {
	var freq [26]int

	for _, letter := range magazine {
		freq[letter-'a']++
	}

	for _, letter := range ransomNote {
		freq[letter-'a']--
		if freq[letter-'a'] < 0 {
			return false
		}
	}

	return true
}
