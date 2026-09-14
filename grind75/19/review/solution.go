package main

import "fmt"

func majorityElement(nums []int) int {
	candidate, count := -1, 0

	for _, num := range nums {
		if candidate == -1 {
			candidate = num
			count = 1
		} else {
			if num != candidate {
				count--
			} else {
				count++
			}
			if count == 0 {
				candidate = -1
			}
		}
	}

	return candidate
}

func main() {
	cases := []struct {
		desc     string
		input    []int
		expected int
	}{
		{"基本多數元素在前段", []int{1, 2, 2}, 2},
		{"多數元素連續出現", []int{1, 1}, 1},
		{"單一元素", []int{5}, 5},
		{"多數元素在中間才反超", []int{2, 1, 1, 1, 2, 1}, 1},
		{"官方範例一", []int{2, 2, 1, 1, 1, 2, 2}, 2},
		{"多數元素恰好過半", []int{6, 5, 5}, 5},
		{"多數元素在最後才確定", []int{3, 3, 4, 2, 4, 4, 2, 4, 4}, 4},
		{"候選人反覆被清空後重選", []int{1, 2, 1, 3, 1, 4, 1}, 1},
	}

	for i, c := range cases {
		got := majorityElement(c.input)
		fmt.Printf("Case %d (%s) [%s]: 輸入=%v => got=%v, expected=%v\n",
			i+1, boolResult(got == c.expected), c.desc, c.input, got, c.expected)
	}
}

func boolResult(pass bool) string {
	if pass {
		return "PASS"
	}
	return "FAIL"
}
