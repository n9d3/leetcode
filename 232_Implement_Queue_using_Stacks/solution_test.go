package leetcode

import (
	"reflect"
	"testing"
)

func TestMyQueue(t *testing.T) {
	tests := []struct {
		name   string
		ops    []string
		params [][]int
		want   []interface{}
	}{
		{
			name:   "Basic Push and Pop",
			ops:    []string{"MyQueue", "push", "push", "peek", "pop", "empty"},
			params: [][]int{{}, {1}, {2}, {}, {}, {}},
			want:   []interface{}{nil, nil, nil, 1, 1, false},
		},
		{
			name:   "Single Element",
			ops:    []string{"MyQueue", "push", "peek", "pop", "empty"},
			params: [][]int{{}, {5}, {}, {}, {}},
			want:   []interface{}{nil, nil, 5, 5, true},
		},
		{
			name:   "Multiple Push and Pop",
			ops:    []string{"MyQueue", "push", "push", "push", "pop", "pop", "peek"},
			params: [][]int{{}, {10}, {20}, {30}, {}, {}, {}},
			want:   []interface{}{nil, nil, nil, nil, 10, 20, 30},
		},
		{
			name:   "Empty Check Multiple Times",
			ops:    []string{"MyQueue", "empty", "push", "empty", "pop", "empty"},
			params: [][]int{{}, {}, {7}, {}, {}, {}},
			want:   []interface{}{nil, true, nil, false, 7, true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var obj MyQueue
			var got []interface{}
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

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s failed: expected %v, got %v", tt.name, tt.want, got)
			}
		})
	}
}
