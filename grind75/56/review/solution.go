package main

import "fmt"

func longestPalindrome(s string) string {
	var result string

	for i := 0; i < len(s); i++ {
		left, right := i, i
		for left >= 0 && right < len(s) {
			if s[left] == s[right] {
				if len(result) < len(s[left:right+1]) {
					result = s[left : right+1]
				}
				left--
				right++
			} else {
				break
			}
		}
	}

	for i := 0; i < len(s); i++ {
		left, right := i, i+1
		for left >= 0 && right < len(s) {
			if s[left] == s[right] {
				if len(result) < len(s[left:right+1]) {
					result = s[left : right+1]
				}
				left--
				right++
			} else {
				break
			}
		}
	}

	return result
}

func main() {
	testCases := []struct {
		desc     string
		s        string
		expected []string // 可能有多種正確答案，列出所有合法答案
	}{
		{"一般案例，奇數長度回文", "babad", []string{"bab", "aba"}},
		{"偶數長度回文", "cbbd", []string{"bb"}},
		{"單一字元", "a", []string{"a"}},
		{"全部相同字元", "aaaa", []string{"aaaa"}},
		{"整個字串本身就是回文", "racecar", []string{"racecar"}},
		{"沒有長度大於1的回文，取任一單字元", "ac", []string{"a", "c"}},
	}

	for i, tc := range testCases {
		got := longestPalindrome(tc.s)

		status := "FAIL"
		for _, exp := range tc.expected {
			if got == exp {
				status = "PASS"
				break
			}
		}

		fmt.Printf("Case %d [%s] (%s): s=%q => got=%q, expected(其中一種)=%v\n",
			i+1, status, tc.desc, tc.s, got, tc.expected)
	}
}
