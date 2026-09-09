package main

import (
	"fmt"
	"reflect"
	"sort"
)

func letterCombinations(digits string) []string {
	// TODO: 你自己實作
	if digits == "" {
		return []string{}
	}

	mp := map[byte][]string{
		'2': {"a", "b", "c"},
		'3': {"d", "e", "f"},
		'4': {"g", "h", "i"},
		'5': {"j", "k", "l"},
		'6': {"m", "n", "o"},
		'7': {"p", "q", "r", "s"},
		'8': {"t", "u", "v"},
		'9': {"w", "x", "y", "z"},
	}

	var result []string
	var path string
	var backtracking func(index int)
	backtracking = func(index int) {
		if len(path) == len(digits) {
			combo := path
			result = append(result, combo)
			return
		}

		for j := 0; j < len(mp[digits[index]]); j++ {
			path += mp[digits[index]][j]
			backtracking(index + 1)
			path = path[:len(path)-1]
		}
	}

	backtracking(0)

	return result
}

func normalize(combos []string) []string {
	result := append([]string{}, combos...)
	sort.Strings(result)
	return result
}

func main() {
	testCases := []struct {
		desc     string
		digits   string
		expected []string
	}{
		{
			desc:     "一般案例，兩個數字",
			digits:   "23",
			expected: []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"},
		},
		{
			desc:     "空字串",
			digits:   "",
			expected: []string{},
		},
		{
			desc:     "單一數字",
			digits:   "2",
			expected: []string{"a", "b", "c"},
		},
		{
			desc:     "含7和9，這兩個按鍵各有4個字母",
			digits:   "79",
			expected: []string{"pw", "px", "py", "pz", "qw", "qx", "qy", "qz", "rw", "rx", "ry", "rz", "sw", "sx", "sy", "sz"},
		},
	}

	for i, tc := range testCases {
		got := letterCombinations(tc.digits)

		status := "PASS"
		if !reflect.DeepEqual(normalize(got), normalize(tc.expected)) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): digits=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.digits, got, tc.expected)
	}
}
