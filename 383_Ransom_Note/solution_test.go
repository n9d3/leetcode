package leetcode

import (
	"reflect"
	"testing"
)

func TestCanConstruct(t *testing.T) {
	tests := []struct {
		name       string
		ransomNote string
		magazine   string
		want       bool
	}{
		{
			name:       "Basic True",
			ransomNote: "a",
			magazine:   "bca",
			want:       true,
		},
		{
			name:       "Basic False",
			ransomNote: "aa",
			magazine:   "ab",
			want:       false,
		},
		{
			name:       "Exact Match",
			ransomNote: "abc",
			magazine:   "abc",
			want:       true,
		},
		{
			name:       "Not Enough Letters",
			ransomNote: "aabb",
			magazine:   "ab",
			want:       false,
		},
		{
			name:       "Duplicate Letters Available",
			ransomNote: "aa",
			magazine:   "aab",
			want:       true,
		},
		{
			name:       "Empty Ransom Note",
			ransomNote: "",
			magazine:   "abc",
			want:       true,
		},
		{
			name:       "Empty Magazine",
			ransomNote: "a",
			magazine:   "",
			want:       false,
		},
		{
			name:       "Both Empty",
			ransomNote: "",
			magazine:   "",
			want:       true,
		},
		{
			name:       "Repeated Characters False",
			ransomNote: "aaab",
			magazine:   "aaba",
			want:       true,
		},
		{
			name:       "Long True Case",
			ransomNote: "leetcode",
			magazine:   "lletcoedetcaode",
			want:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canConstruct(tt.ransomNote, tt.magazine)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
