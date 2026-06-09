package p0383

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestCanConstruct(t *testing.T) {
	tests := []struct {
		name       string
		ransomNote string
		magazine   string
		want       bool
	}{
		{"basic true", "a", "bca", true},
		{"basic false", "aa", "ab", false},
		{"exact match", "abc", "abc", true},
		{"not enough letters", "aabb", "ab", false},
		{"duplicate letters available", "aa", "aab", true},
		{"empty ransom note", "", "abc", true},
		{"empty magazine", "a", "", false},
		{"both empty", "", "", true},
		{"long true case", "leetcode", "lletcoedetcaode", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, canConstruct(tt.ransomNote, tt.magazine), tt.want)
		})
	}
}
