package main

import (
	"fmt"
	"reflect"
)

func findAnagrams(s string, p string) []int {
	// TODO: 你自己實作
	if len(s) < len(p) {
		return []int{}
	}
	var freq [26]int
	var window [26]int
	for i := 0; i < len(p); i++ {
		freq[p[i]-'a'] += 1
	}
	for i := 0; i < len(p); i++ {
		window[s[i]-'a'] += 1
	}

	result := []int{}

	for i := 0; i <= len(s)-len(p); i++ {
		if i > 0 {
			window[s[i-1]-'a']--
			window[s[i+len(p)-1]-'a']++
		}
		if freq == window {
			result = append(result, i)
		}
	}

	return result
}

func main() {
	testCases := []struct {
		desc     string
		s, p     string
		expected []int
	}{
		{"一般案例，兩個anagram", "cbaebabacd", "abc", []int{0, 6}},
		{"連續重疊的anagram", "abab", "ab", []int{0, 1, 2}},
		{"沒有找到任何anagram", "aaaaaaaaaa", "b", []int{}},
		{"p比s長，不可能有解", "a", "ab", []int{}},
		{"s和p長度相同且相符", "ab", "ab", []int{0}},
		{"全部字元相同", "aaa", "aa", []int{0, 1}},
	}

	for i, tc := range testCases {
		got := findAnagrams(tc.s, tc.p)

		status := "PASS"
		if !reflect.DeepEqual(got, tc.expected) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): s=%q, p=%q => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.s, tc.p, got, tc.expected)
	}
}
