package _7

func longestPalindromeReview(s string) int {
	freq := make(map[rune]int)

	for _, letter := range s {
		freq[letter]++
	}

	result := 0
	hasOdd := false
	for _, i := range freq {
		if i%2 == 0 {
			result += i
		} else {
			hasOdd = true
			result += i - 1
		}
	}

	if hasOdd {
		return result + 1
	}

	return result
}
