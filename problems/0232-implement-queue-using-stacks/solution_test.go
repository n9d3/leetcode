package p0232

import (
	"testing"

	"github.com/n9d3/leetcode/internal/testutil"
)

func TestMyQueue(t *testing.T) {
	tests := []struct {
		name   string
		ops    []string
		params [][]int
		want   []any
	}{
		{
			name:   "basic push and pop",
			ops:    []string{"MyQueue", "push", "push", "peek", "pop", "empty"},
			params: [][]int{{}, {1}, {2}, {}, {}, {}},
			want:   []any{nil, nil, nil, 1, 1, false},
		},
		{
			name:   "single element",
			ops:    []string{"MyQueue", "push", "peek", "pop", "empty"},
			params: [][]int{{}, {5}, {}, {}, {}},
			want:   []any{nil, nil, 5, 5, true},
		},
		{
			name:   "multiple push and pop",
			ops:    []string{"MyQueue", "push", "push", "push", "pop", "pop", "peek"},
			params: [][]int{{}, {10}, {20}, {30}, {}, {}, {}},
			want:   []any{nil, nil, nil, nil, 10, 20, 30},
		},
		{
			name:   "empty check",
			ops:    []string{"MyQueue", "empty", "push", "empty", "pop", "empty"},
			params: [][]int{{}, {}, {7}, {}, {}, {}},
			want:   []any{nil, true, nil, false, 7, true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var obj MyQueue
			var got []any
			for i, op := range tt.ops {
				switch op {
				case "MyQueue":
					obj = Constructor()
					got = append(got, nil)
				case "push":
					obj.Push(tt.params[i][0])
					got = append(got, nil)
				case "pop":
					got = append(got, obj.Pop())
				case "peek":
					got = append(got, obj.Peek())
				case "empty":
					got = append(got, obj.Empty())
				}
			}
			testutil.AssertEqual(t, got, tt.want)
		})
	}
}
