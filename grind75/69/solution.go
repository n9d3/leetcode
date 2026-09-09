package main

import "fmt"

// required：t裡不同字元的種類數（例如"ABC"是3種，"aa"是1種）
// formed：目前窗口裡，有幾種字元的數量,已經達到need要求的數量
func minWindow(s string, t string) string {
	// TODO: 你自己實作
	need, window := make(map[byte]int), make(map[byte]int)
	required, formed := 0, 0

	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}
	required = len(need)

	left, right := 0, 0
	var result string
	for right < len(s) {
		window[s[right]]++
		if v, ok := need[s[right]]; ok {
			if window[s[right]] == v {
				formed++
			}
		}
		right++
		for formed == required {
			if result == "" {
				result = s[left:right]
			} else if len(result) > len(s[left:right]) {
				result = s[left:right]
			}
			window[s[left]]--
			if v, ok := need[s[left]]; ok {
				if window[s[left]] < v {
					formed--
				}
			}
			left++
		}
	}

	return result
}

func main() {
	testCases := []struct {
		desc     string
		s, t     string
		expected string
	}{
		{"一般案例，LeetCode官方範例", "ADOBECODEBANC", "ABC", "BANC"},
		{"s裡沒有符合的窗口", "a", "aa", ""},
		{"s和t長度相同且相符", "a", "a", "a"},
		{"t包含重複字元，需要對應足夠數量", "aa", "aa", "aa"},
		{"需要涵蓋所有重複字元，不能只出現一次", "aaflslflsldkalskaaa", "aaa", "aaa"},
	}

	for i, tc := range testCases {
		got := minWindow(tc.s, tc.t)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): s=%q, t=%q => got=%q, expected=%q\n",
			i+1, status, tc.desc, tc.s, tc.t, got, tc.expected)
	}
}
