package main

import (
	"fmt"
	"sort"
)

func groupAnagrams(strs []string) [][]string {
	// TODO: 你自己實作
	mp := make(map[[26]int][]string, len(strs))
	for _, str := range strs {
		var temp [26]int
		for i := 0; i < len(str); i++ {
			temp[str[i]-'a']++
		}
		mp[temp] = append(mp[temp], str)
	}

	var result [][]string
	for _, m := range mp {
		result = append(result, m)
	}

	return result
}

type testCase struct {
	desc string
	strs []string
}

func main() {
	tests := []testCase{
		{desc: "基本案例", strs: []string{"eat", "tea", "tan", "ate", "nat", "bat"}},
		{desc: "空字串陣列", strs: []string{}},
		{desc: "含空字串元素", strs: []string{""}},
		{desc: "多個空字串", strs: []string{"", ""}},
		{desc: "單一元素", strs: []string{"abc"}},
		{desc: "全部都是同一組anagram", strs: []string{"abc", "bca", "cab"}},
		{desc: "全部都不同組", strs: []string{"abc", "def", "ghi"}},
		{desc: "含重複字元的字串", strs: []string{"aab", "aba", "baa"}},
		{desc: "長度不同但無法組成anagram", strs: []string{"a", "ab", "abc"}},
		{desc: "單一字元重複多次", strs: []string{"a", "a", "a"}},
	}

	for i, tc := range tests {
		got := groupAnagrams(tc.strs)
		status := "PASS"
		if !sameGroups(got, tc.strs) {
			status = "FAIL"
		}
		fmt.Printf("Case %d (%s) [%s] (strs=%v): got=%v \n",
			i+1, status, tc.desc, tc.strs, got)
	}
}

// sameGroups 驗證分組結果是否正確:每個原始字串都被分到正確的組別,
// 且組內每個字串跟其他成員互為 anagram,組間不應該混雜不同的 anagram 類別
func sameGroups(got [][]string, original []string) bool {
	total := 0
	seen := make(map[string]bool)
	for _, group := range got {
		if len(group) == 0 {
			return false
		}
		key := sortedKey(group[0])
		for _, s := range group {
			if sortedKey(s) != key {
				return false
			}
			seen[s] = true
			total++
		}
	}
	if total != len(original) {
		return false
	}
	for _, s := range original {
		if !seen[s] {
			return false
		}
	}
	return true
}

func sortedKey(s string) string {
	b := []byte(s)
	sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
	return string(b)
}
