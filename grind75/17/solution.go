package _7

func longestPalindrome(s string) int {
	freq := make(map[rune]int)
	for _, c := range s {
		freq[c]++
	}

	ans := 0
	haveOdd := false
	for _, c := range freq {
		if c%2 == 0 {
			ans += c
		} else {
			haveOdd = true
			ans += c - 1
		}
	}
	if haveOdd {
		return ans + 1
	} else {
		return ans
	}
}
