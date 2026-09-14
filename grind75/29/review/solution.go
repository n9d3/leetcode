package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	seen := make(map[byte]int) // 放index
	left, maxLen := 0, 0
	for i := 0; i < len(s); i++ {
		if index, exist := seen[s[i]]; exist {
			if index >= left {
				left = index + 1
			}
		}
		seen[s[i]] = i
		maxLen = max(maxLen, i-left+1)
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

		fmt.Printf("Case %d (%s) [%s]: s=%q => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.s, got, tc.expected)
	}
}
