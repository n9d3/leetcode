package p0027

import "testing"

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		val      int
		wantLen  int
		wantNums []int
	}{
		{"remove 3s", []int{3, 2, 2, 3}, 3, 2, []int{2, 2}},
		{"remove 2s", []int{0, 1, 2, 2, 3, 0, 4, 2}, 2, 5, []int{0, 1, 3, 0, 4}},
		{"empty input", []int{}, 1, 0, []int{}},
		{"all match", []int{1, 1, 1, 1}, 1, 0, []int{}},
		{"none match", []int{2, 2, 3, 3}, 1, 4, []int{2, 2, 3, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := append([]int(nil), tt.nums...)
			gotLen := removeElement(input, tt.val)
			if gotLen != tt.wantLen {
				t.Errorf("length: got %d, want %d", gotLen, tt.wantLen)
			}
			for j := 0; j < gotLen; j++ {
				if !contains(tt.wantNums, input[j]) {
					t.Errorf("unexpected element %d at index %d", input[j], j)
				}
			}
		})
	}
}

func contains(arr []int, val int) bool {
	for _, v := range arr {
		if v == val {
			return true
		}
	}
	return false
}
