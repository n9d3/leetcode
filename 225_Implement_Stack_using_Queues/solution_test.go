package leetcode

import "testing"

func TestMyStack(t *testing.T) {
	type operation struct {
		op    string
		value int
		want  any
	}

	tests := []struct {
		name       string
		operations []operation
	}{
		{
			name: "Basic push/pop/top",
			operations: []operation{
				{"push", 1, nil},
				{"push", 2, nil},
				{"top", 0, 2},
				{"pop", 0, 2},
				{"empty", 0, false},
			},
		},
		{
			name: "Push one element and pop",
			operations: []operation{
				{"push", 10, nil},
				{"top", 0, 10},
				{"pop", 0, 10},
				{"empty", 0, true},
			},
		},
		{
			name: "Multiple push and pop to empty",
			operations: []operation{
				{"push", 3, nil},
				{"push", 4, nil},
				{"push", 5, nil},
				{"pop", 0, 5},
				{"pop", 0, 4},
				{"pop", 0, 3},
				{"empty", 0, true},
			},
		},
		{
			name: "Interleaved push and pop",
			operations: []operation{
				{"push", 7, nil},
				{"push", 8, nil},
				{"pop", 0, 8},
				{"push", 9, nil},
				{"top", 0, 9},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stack := Constructor() // your stack constructor function

			for _, op := range tt.operations {
				switch op.op {
				case "push":
					stack.Push(op.value)
				case "pop":
					got := stack.Pop()
					if got != op.want {
						t.Errorf("Pop() = %v, want %v", got, op.want)
					}
				case "top":
					got := stack.Top()
					if got != op.want {
						t.Errorf("Top() = %v, want %v", got, op.want)
					}
				case "empty":
					got := stack.Empty()
					if got != op.want {
						t.Errorf("Empty() = %v, want %v", got, op.want)
					}
				}
			}
		})
	}
}
