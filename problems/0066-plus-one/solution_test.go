package p0066

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestPlusOne(t *testing.T) {
	tests := []struct {
		name   string
		digits []int
		want   []int
	}{
		{"simple no carry", []int{1, 2, 3}, []int{1, 2, 4}},
		{"carry single digit", []int{1, 2, 9}, []int{1, 3, 0}},
		{"carry all digits", []int{9, 9, 9}, []int{1, 0, 0, 0}},
		{"single digit no carry", []int{0}, []int{1}},
		{"single digit with carry", []int{9}, []int{1, 0}},
		{"middle carry", []int{4, 5, 9, 9}, []int{4, 6, 0, 0}},
		{"leading zeros preserved", []int{0, 0, 9}, []int{0, 1, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, plusOne(tt.digits), tt.want)
		})
	}
}
