package p0316

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestRemoveDuplicateLetters(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"example1", "bcabc", "abc"},
		{"example2", "cbacdcbc", "acdb"},
		{"all unique", "abcdefg", "abcdefg"},
		{"all same", "aaaaaaa", "a"},
		{"reverse alphabet", "zyxwvutsrqponmlkjihgfedcba", "zyxwvutsrqponmlkjihgfedcba"},
		{"multiple choices", "abacb", "abc"},
		{"longer input", "thesqtitxyetpxloeevdeqifkz", "hesitxyplovdqfkz"},
		{"zigzag order", "cbacdcbcabcda", "abcd"},
		{"empty string", "", ""},
		{"single char", "a", "a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, removeDuplicateLetters(tt.s), tt.want)
		})
	}
}
