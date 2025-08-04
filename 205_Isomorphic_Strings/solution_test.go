package leetcode

import "testing"

func TestIsIsomorphic(t *testing.T) {
	tests := []struct {
		name string
		s    string
		t    string
		want bool
	}{
		{
			name: "Basic True",
			s:    "egg",
			t:    "add",
			want: true,
		},
		{
			name: "Basic False",
			s:    "foo",
			t:    "bar",
			want: false,
		},
		{
			name: "Single Character",
			s:    "a",
			t:    "a",
			want: true,
		},
		{
			name: "Different Length",
			s:    "ab",
			t:    "aa",
			want: false,
		},
		{
			name: "Repeated Pattern True",
			s:    "paper",
			t:    "title",
			want: true,
		},
		{
			name: "Repeated Pattern False",
			s:    "abca",
			t:    "zbxx", // 'a' 第一次映射 z，第二次卻想映射 x
			want: false,
		},
		{
			name: "All Unique Mapping True",
			s:    "abc",
			t:    "def",
			want: true,
		},
		{
			name: "All Unique Mapping False",
			s:    "ab",
			t:    "cc",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isIsomorphic(tt.s, tt.t)
			if got != tt.want {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
