package _5

import (
	"strings"
	"unicode"
)

func isPalindrome2(s string) bool {
	var sb strings.Builder

	for _, c := range s {
		if (unicode.IsLetter(c) || unicode.IsDigit(c)) && c <= unicode.MaxASCII {
			sb.WriteRune(unicode.ToLower(c))
		}
	}

	str := sb.String()
	for x := 0; x < len(str)/2; x++ {
		if str[x] != str[len(str)-1-x] {
			return false
		}
	}

	return true
}

func isPalindrome(s string) bool {
	left, right := 0, len(s)-1

	for left < right {
		for left < right && (!unicode.IsLetter(rune(s[left])) && !unicode.IsDigit(rune(s[left]))) {
			left++
		}
		for left < right && (!unicode.IsLetter(rune(s[right])) && !unicode.IsDigit(rune(s[right]))) {
			right--
		}

		if unicode.ToLower(rune(s[left])) != unicode.ToLower(rune(s[right])) {
			return false
		}
		left++
		right--
	}

	return true
}
