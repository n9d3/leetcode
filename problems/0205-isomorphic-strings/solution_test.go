package p0205

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestIsIsomorphic(t *testing.T) {
	tests := []struct {
		name string
		s    string
		u    string
		want bool
	}{
		{"basic true", "egg", "add", true},
		{"basic false", "foo", "bar", false},
		{"single char", "a", "a", true},
		{"different mapping", "ab", "aa", false},
		{"repeated pattern true", "paper", "title", true},
		{"repeated pattern false", "abca", "zbxx", false},
		{"all unique true", "abc", "def", true},
		{"all unique false", "ab", "cc", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, isIsomorphic(tt.s, tt.u), tt.want)
		})
	}
}
