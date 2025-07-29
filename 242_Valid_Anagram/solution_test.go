package leetcode

import "testing"

func TestIsAnagram(t *testing.T) {
	tests := []struct {
		name string
		s    string
		t    string
		want bool
	}{
		// 基本範例
		{name: "Basic_True", s: "anagram", t: "nagaram", want: true},
		{name: "Basic_False", s: "rat", t: "car", want: false},

		// 空字串
		{name: "EmptyStrings", s: "", t: "", want: true},

		// 不同長度
		{name: "DifferentLength", s: "a", t: "aa", want: false},

		// 含重複字元
		{name: "WithDuplicateChars", s: "aabbcc", t: "abcabc", want: true},

		// 特殊字元
		{name: "SpecialChars", s: "a!b@", t: "b@a!", want: true},

		// Unicode 字元 (假設題目允許)
		{name: "UnicodeChars", s: "你好嗎", t: "嗎你好", want: true},
		{name: "UnicodeChars_False", s: "你好嗎", t: "你好好", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAnagram(tt.s, tt.t)
			if got != tt.want {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
