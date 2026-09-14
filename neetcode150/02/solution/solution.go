package main

import "fmt"

func isAnagram(s string, t string) bool {
	// TODO: 你自己實作
	if len(s) != len(t) {
		return false
	}

	freq := make(map[byte]int)
	for i := 0; i < len(s); i++ {
		freq[s[i]]++
	}

	for i := 0; i < len(t); i++ {
		freq[t[i]]--
		if freq[t[i]] < 0 {
			return false
		}
	}

	for _, f := range freq {
		if f != 0 {
			return false
		}
	}

	return true
}

type testCase struct {
	desc     string
	s        string
	t        string
	expected bool
}

func main() {
	tests := []testCase{
		{desc: "基本 anagram", s: "anagram", t: "nagaram", expected: true},
		{desc: "基本非 anagram", s: "rat", t: "car", expected: false},
		{desc: "長度不同", s: "ab", t: "a", expected: false},
		{desc: "空字串", s: "", t: "", expected: true},
		{desc: "單一字元相同", s: "a", t: "a", expected: true},
		{desc: "單一字元不同", s: "a", t: "b", expected: false},
		{desc: "重複字元次數需一致", s: "aacc", t: "ccac", expected: false},
		{desc: "全部相同字元", s: "aaaa", t: "aaaa", expected: true},
		{desc: "字元種類相同但次數不同", s: "aabbcc", t: "abcabc", expected: true},
		{desc: "含所有26個字母各一次(順序不同)", s: "abcdefghijklmnopqrstuvwxyz", t: "zyxwvutsrqponmlkjihgfedcba", expected: true},
	}

	for i, tc := range tests {
		got := isAnagram(tc.s, tc.t)
		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}
		fmt.Printf("Case %d (%s) [%s] (s=%q, t=%q): got=%v, expected=%v \n",
			i+1, status, tc.desc, tc.s, tc.t, got, tc.expected)
	}
}
