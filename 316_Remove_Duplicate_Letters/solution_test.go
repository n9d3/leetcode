package leetcode

import (
	"reflect"
	"testing"
)

func TestRemoveDuplicateLetters(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "Example1",
			s:    "bcabc",
			want: "abc",
		},
		{
			name: "Example2",
			s:    "cbacdcbc",
			want: "acdb",
		},
		{
			name: "AllUnique",
			s:    "abcdefg",
			want: "abcdefg",
		},
		{
			name: "AllSameLetters",
			s:    "aaaaaaa",
			want: "a",
		},
		{
			name: "ReverseAlphabet",
			s:    "zyxwvutsrqponmlkjihgfedcba",
			want: "zyxwvutsrqponmlkjihgfedcba",
		},
		{
			name: "MultipleChoices",
			s:    "abacb",
			want: "abc",
		},
		{
			name: "LongerInput",
			s:    "thesqtitxyetpxloeevdeqifkz",
			want: "hesitxyplovdqfkz",
		},
		{
			name: "ZigzagOrder",
			s:    "cbacdcbcabcda",
			want: "abcd",
		},
		{
			name: "EmptyString",
			s:    "",
			want: "",
		},
		{
			name: "SingleCharacter",
			s:    "a",
			want: "a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := removeDuplicateLetters(tt.s)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("removeDuplicateLetters(%q) = %q; want %q", tt.s, got, tt.want)
			}
		})
	}
}
