package main

import (
	"fmt"
	"reflect"
)

//func findAnagrams(s string, p string) []int {
//	if len(s) < len(p) {
//		return []int{}
//	}
//	var freq [26]int
//	var window [26]int
//	for i := 0; i < len(p); i++ {
//		freq[p[i]-'a']++
//	}
//	for i := 0; i < len(p); i++ {
//		window[s[i]-'a']++
//	}
//
//	result := []int{}
//	for i := 0; i <= len(s)-len(p); i++ {
//		if i > 0 {
//			window[s[i-1]-'a']--
//			window[s[i+len(p)-1]-'a']++
//		}
//		if freq == window {
//			result = append(result, i)
//		}
//	}
//
//	return result
//}

func findAnagrams(s string, p string) []int {
	if len(s) < len(p) {
		return []int{}
	}
	need, window := make(map[byte]int, len(p)), make(map[byte]int, len(p))
	for i := 0; i < len(p); i++ {
		need[p[i]]++
	}

	required, matched := 0, 0
	required = len(need)
	var result []int

	for i := 0; i < len(s); i++ {
		c := s[i]
		window[c]++
		if window[c] == need[c] {
			matched++
		}

		if i >= len(p) {
			left := s[i-len(p)]
			if window[left] == need[left] {
				matched--
			}
			window[left]--
		}

		if matched == required {
			result = append(result, i-len(p)+1)
		}
	}

	if len(result) == 0 {
		return []int{}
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
