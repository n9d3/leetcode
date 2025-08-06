package leetcode

import "testing"

func TestValidParentheses(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{
			name: "Empty string",
			s:    "",
			want: true,
		},
		{
			name: "Single pair parentheses",
			s:    "()",
			want: true,
		},
		{
			name: "Single pair brackets",
			s:    "[]",
			want: true,
		},
		{
			name: "Single pair curly braces",
			s:    "{}",
			want: true,
		},
		{
			name: "Nested parentheses",
			s:    "({[]})",
			want: true,
		},
		{
			name: "Sequential pairs",
			s:    "()[]{}",
			want: true,
		},
		{
			name: "Mixed but valid",
			s:    "{[()()]()}",
			want: true,
		},
		{
			name: "Unmatched opening",
			s:    "(",
			want: false,
		},
		{
			name: "Unmatched closing",
			s:    "]",
			want: false,
		},
		{
			name: "Incorrect order",
			s:    "(]",
			want: false,
		},
		{
			name: "Partially correct nested",
			s:    "([)]",
			want: false,
		},
		{
			name: "Extra opening brackets",
			s:    "((()))[",
			want: false,
		},
		{
			name: "Extra closing brackets",
			s:    "((()))]",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValid(tt.s) // 這裡呼叫你的主程式函數
			if got != tt.want {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
