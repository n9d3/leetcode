package leetcode

import "testing"

func TestContainsDuplicate(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want bool
	}{
		{
			name: "No duplicates",
			nums: []int{1, 2, 3, 4},
			want: false,
		},
		{
			name: "Has duplicates",
			nums: []int{1, 2, 3, 1},
			want: true,
		},
		{
			name: "Single element",
			nums: []int{99},
			want: false,
		},
		{
			name: "All duplicates",
			nums: []int{5, 5, 5, 5},
			want: true,
		},
		{
			name: "Large input no duplicates",
			nums: func() []int {
				arr := make([]int, 10000)
				for i := 0; i < 10000; i++ {
					arr[i] = i
				}
				return arr
			}(),
			want: false,
		},
		{
			name: "Large input with duplicates at end",
			nums: func() []int {
				arr := make([]int, 10000)
				for i := 0; i < 9999; i++ {
					arr[i] = i
				}
				arr[9999] = 1
				return arr
			}(),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsDuplicate(tt.nums)
			if got != tt.want {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
