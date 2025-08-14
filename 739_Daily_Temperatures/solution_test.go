package leetcode

import (
	"reflect"
	"testing"
)

func TestDailyTemperatures(t *testing.T) {
	tests := []struct {
		name         string
		temperatures []int
		want         []int
	}{
		{
			name:         "Simple increasing",
			temperatures: []int{73, 74, 75, 76},
			want:         []int{1, 1, 1, 0},
		},
		{
			name:         "Simple decreasing",
			temperatures: []int{76, 75, 74, 73},
			want:         []int{0, 0, 0, 0},
		},
		{
			name:         "Same temperature",
			temperatures: []int{70, 70, 70, 70},
			want:         []int{0, 0, 0, 0},
		},
		{
			name:         "Spike in the middle",
			temperatures: []int{70, 71, 72, 80, 60},
			want:         []int{1, 1, 1, 0, 0},
		},
		{
			name:         "Zigzag pattern",
			temperatures: []int{70, 71, 70, 71, 70, 71},
			want:         []int{1, 0, 1, 0, 1, 0},
		},
		{
			name:         "Large drop then rise",
			temperatures: []int{90, 80, 70, 60, 100},
			want:         []int{4, 3, 2, 1, 0},
		},
		{
			name:         "Single element",
			temperatures: []int{70},
			want:         []int{0},
		},
		{
			name:         "Two elements with increase",
			temperatures: []int{70, 71},
			want:         []int{1, 0},
		},
		{
			name:         "Two elements with decrease",
			temperatures: []int{71, 70},
			want:         []int{0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dailyTemperatures(tt.temperatures)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dailyTemperatures(%v) = %v, want %v", tt.temperatures, got, tt.want)
			}
		})
	}
}
