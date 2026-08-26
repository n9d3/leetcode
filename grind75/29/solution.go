package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	// TODO: 你自己實作
	seen := make(map[byte]int)
	l, maxLen := 0, 0
	for r := 0; r < len(s); r++ {
		if index, exist := seen[s[r]]; exist {
			if index >= l {
				l = index + 1
			}
		}
		seen[s[r]] = r
		maxLen = max(maxLen, r-l+1)
	}

	return maxLen
}

func main() {
	testCases := []struct {
		desc     string
		s        string
		expected int
	}{
		{"一般案例，中間有重複", "abcabcbb", 3},
		{"全部相同字元", "bbbbb", 1},
		{"沒有重複，遞增後又重複", "pwwkew", 3},
		{"空字串", "", 0},
		{"單一字元", "a", 1},
		{"全部都不重複", "abcdef", 6},
		{"重複出現在較早位置，需要移動 left 到重複點之後", "abba", 2},
	}

	for i, tc := range testCases {
		got := lengthOfLongestSubstring(tc.s)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): s=%q => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.s, got, tc.expected)
	}
}
