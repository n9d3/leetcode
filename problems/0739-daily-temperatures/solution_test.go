package p0739

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestDailyTemperatures(t *testing.T) {
	tests := []struct {
		name         string
		temperatures []int
		want         []int
	}{
		{"simple increasing", []int{73, 74, 75, 76}, []int{1, 1, 1, 0}},
		{"simple decreasing", []int{76, 75, 74, 73}, []int{0, 0, 0, 0}},
		{"same temperature", []int{70, 70, 70, 70}, []int{0, 0, 0, 0}},
		{"spike in middle", []int{70, 71, 72, 80, 60}, []int{1, 1, 1, 0, 0}},
		{"zigzag", []int{70, 71, 70, 71, 70, 71}, []int{1, 0, 1, 0, 1, 0}},
		{"large drop then rise", []int{90, 80, 70, 60, 100}, []int{4, 3, 2, 1, 0}},
		{"single element", []int{70}, []int{0}},
		{"two increasing", []int{70, 71}, []int{1, 0}},
		{"two decreasing", []int{71, 70}, []int{0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testutil.AssertEqual(t, dailyTemperatures(tt.temperatures), tt.want)
		})
	}
}
