package leetcode

import "testing"

func TestMinStack(t *testing.T) {
	tests := []struct {
		name   string
		ops    []string
		values []int
		want   []int
	}{
		{
			name:   "Basic Push and GetMin",
			ops:    []string{"push", "push", "getMin"},
			values: []int{5, 2, 0},
			want:   []int{2}, // getMin = 2
		},
		{
			name:   "Push Pop and Top",
			ops:    []string{"push", "push", "pop", "top"},
			values: []int{3, 1, 0, 0},
			want:   []int{3}, // top = 3
		},
		{
			name:   "Push Multiple and GetMin After Pop",
			ops:    []string{"push", "push", "push", "getMin", "pop", "getMin"},
			values: []int{2, 0, 3, 0, 0, 0},
			want:   []int{0, 0}, // getMin sequence: 0 -> 0
		},
		{
			name:   "GetMin Changes After Pop",
			ops:    []string{"push", "push", "push", "getMin", "pop", "getMin"},
			values: []int{2, 0, -1, 0, 0, 0},
			want:   []int{-1, 0}, // getMin sequence: -1 -> 0
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stack := Constructor()
			got := []int{}
			idx := 0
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
				idx++
			}

			if len(got) != len(tt.want) {
				t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
			} else {
				for i := range got {
					if got[i] != tt.want[i] {
						t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
						break
					}
				}
			}
		})
	}
}
