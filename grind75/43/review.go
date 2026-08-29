package main

import (
	"fmt"
	"reflect"
	"sort"
)

func combinationSumReview(candidates []int, target int) [][]int {

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i] < candidates[j]
	})

	var result [][]int
	var path []int

	var backtracking func(lastIndex, remain int)
	backtracking = func(lastIndex, remain int) {
		if remain == 0 {
			combo := append([]int{}, path...) // 找到解時複製一份存進 result
			result = append(result, combo)
			return
		}

		for i := lastIndex; i < len(candidates); i++ {
			if candidates[i] <= remain {
				path = append(path, candidates[i])
				backtracking(i, remain-candidates[i])
				path = path[:len(path)-1]
			} else {
				break
			}
		}
	}

	backtracking(0, target)
	return result
}

// 輔助函式：正規化結果以便比較（每個組合內排序 + 整體排序，順序不影響比較結果）
func normalizeReview(combos [][]int) [][]int {
	result := make([][]int, len(combos))
	for i, c := range combos {
		tmp := make([]int, len(c))
		copy(tmp, c)
		sort.Ints(tmp)
		result[i] = tmp
	}
	sort.Slice(result, func(i, j int) bool {
		for k := 0; k < len(result[i]) && k < len(result[j]); k++ {
			if result[i][k] != result[j][k] {
				return result[i][k] < result[j][k]
			}
		}
		return len(result[i]) < len(result[j])
	})
	return result
}

func main() {
	testCases := []struct {
		desc       string
		candidates []int
		target     int
		expected   [][]int
	}{
		{
			desc:       "一般案例，含重複使用同一數字",
			candidates: []int{2, 3, 6, 7},
			target:     7,
			expected:   [][]int{{2, 2, 3}, {7}},
		},
		{
			desc:       "多組解，數字可重複使用多次",
			candidates: []int{2, 3, 5},
			target:     8,
			expected:   [][]int{{2, 2, 2, 2}, {2, 3, 3}, {3, 5}},
		},
		{
			desc:       "沒有解",
			candidates: []int{2},
			target:     1,
			expected:   [][]int{},
		},
		{
			desc:       "單一候選數字，剛好整除",
			candidates: []int{1},
			target:     2,
			expected:   [][]int{{1, 1}},
		},
	}

	for i, tc := range testCases {
		got := combinationSumReview(tc.candidates, tc.target)

		status := "PASS"
		if !reflect.DeepEqual(normalizeReview(got), normalizeReview(tc.expected)) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): candidates=%v, target=%d => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.candidates, tc.target, got, tc.expected)
	}
}
