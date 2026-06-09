package p0155

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMinStack(t *testing.T) {
	tests := []struct {
		name   string
		ops    []string
		values []int
		want   []int
	}{
		{
			name:   "basic push and getMin",
			ops:    []string{"push", "push", "getMin"},
			values: []int{5, 2, 0},
			want:   []int{2},
		},
		{
			name:   "push pop and top",
			ops:    []string{"push", "push", "pop", "top"},
			values: []int{3, 1, 0, 0},
			want:   []int{3},
		},
		{
			name:   "getMin after pop stays same",
			ops:    []string{"push", "push", "push", "getMin", "pop", "getMin"},
			values: []int{2, 0, 3, 0, 0, 0},
			want:   []int{0, 0},
		},
		{
			name:   "getMin changes after pop",
			ops:    []string{"push", "push", "push", "getMin", "pop", "getMin"},
			values: []int{2, 0, -1, 0, 0, 0},
			want:   []int{-1, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stack := Constructor()
			var got []int
			for i, op := range tt.ops {
				switch op {
				case "push":
					stack.Push(tt.values[i])
				case "pop":
					stack.Pop()
				case "top":
					got = append(got, stack.Top())
				case "getMin":
					got = append(got, stack.GetMin())
				}
			}
			testutil.AssertEqual(t, got, tt.want)
		})
	}
}
