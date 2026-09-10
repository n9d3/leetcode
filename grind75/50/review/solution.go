package main

import "fmt"

func wordBreak(s string, wordDict []string) bool {
	dict := make(map[string]struct{}, len(wordDict))
	for _, word := range wordDict {
		dict[word] = struct{}{}
	}
	dp := make([]bool, len(s)+1)
	dp[0] = true
	for i := 1; i <= len(s); i++ {
		for j := 0; j < i; j++ {
			if dp[j] {
				if _, exist := dict[s[j:i]]; exist {
					dp[i] = true
					break
				}
			}
		}
	}

	return dp[len(s)]
}

func main() {
	testCases := []struct {
		desc     string
		s        string
		wordDict []string
		expected bool
	}{
		{"一般案例，可以拆分", "leetcode", []string{"leet", "code"}, true},
		{"單字需要重複使用", "applepenapple", []string{"apple", "pen"}, true},
		{"無法拆分", "catsandog", []string{"cats", "dog", "sand", "and", "cat"}, false},
		{"整個字串本身就在字典裡", "hello", []string{"hello"}, true},
		{"單一字元無法拆分", "a", []string{"b"}, false},
		{"需要嘗試多種切法才找到正確組合", "aaaaaaa", []string{"aaaa", "aaa"}, true},
	}

	for i, tc := range testCases {
		got := wordBreak(tc.s, tc.wordDict)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): s=%q, wordDict=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.s, tc.wordDict, got, tc.expected)
	}
}
