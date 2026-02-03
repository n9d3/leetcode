package __Longest_Substring_Without_Repeating_Characters

import "testing"

func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"basic1", "abcabcbb", 3},
		{"basic2", "bbbbb", 1},
		{"basic3", "pwwkew", 3},

		{"shrink1", "abba", 2},
		{"shrink2", "dvdf", 3},
		{"shrink3", "anviaj", 5},

		{"empty", "", 0},
		{"single", "a", 1},
		{"double", "aa", 1},

		{"mid_repeat1", "tmmzuxt", 5},
		{"mid_repeat2", "abcadef", 6},
		{"mid_repeat3", "abcbde", 4},

		{"mix1", "123451236", 6},
		{"mix2", "a1b2c3a4", 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := lengthOfLongestSubstring(tt.s)
			if got != tt.want {
				t.Fatalf("s=%v want=%v got=%v", tt.s, tt.want, got)
			}
		})
	}
}
