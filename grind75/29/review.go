package main

func lengthOfLongestSubstringReview(s string) int {
	seen := make(map[byte]int)
	l, maxlength := 0, 0

	for r := 0; r < len(s); r++ {
		if index, exist := seen[s[r]]; exist {
			if index >= l {
				l = index + 1
			}
		}
		seen[s[r]] = r
		maxlength = max(maxlength, r-l+1)
	}

	return maxlength
}
