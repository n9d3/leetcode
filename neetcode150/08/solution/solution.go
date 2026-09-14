package main

import "fmt"

func topKFrequent(nums []int, k int) []int {
	// TODO: 你自己實作

	freq := make(map[int]int)
	for _, num := range nums {
		freq[num]++
	}

	bucket := make([][]int, len(nums)+1)
	for key, value := range freq {
		bucket[value] = append(bucket[value], key)
	}

	var result []int
	for i := len(bucket) - 1; i >= 0; i-- {
		idx := 0
		for idx < len(bucket[i]) {
			result = append(result, bucket[i][idx])
			if len(result) == k {
				return result
			}
			idx++
		}
	}

	return result
}

type testCase struct {
	desc     string
	nums     []int
	k        int
	expected []int
}

func main() {
	tests := []testCase{
		{desc: "基本案例", nums: []int{1, 1, 1, 2, 2, 3}, k: 2, expected: []int{1, 2}},
		{desc: "單一元素", nums: []int{1}, k: 1, expected: []int{1}},
		{desc: "k等於不重複元素總數", nums: []int{1, 2, 3, 4}, k: 4, expected: []int{1, 2, 3, 4}},
		{desc: "全部頻率相同", nums: []int{5, 5, 6, 6, 7, 7}, k: 2, expected: []int{5, 6}},
		{desc: "含負數", nums: []int{-1, -1, -1, 2, 2, 3}, k: 1, expected: []int{-1}},
		{desc: "大量重複單一元素", nums: []int{4, 4, 4, 4, 4, 4}, k: 1, expected: []int{4}},
		{desc: "k=1只取最高頻", nums: []int{1, 2, 2, 3, 3, 3}, k: 1, expected: []int{3}},
		{desc: "頻率階梯狀分布", nums: []int{1, 2, 2, 3, 3, 3, 4, 4, 4, 4}, k: 3, expected: []int{4, 3, 2}},
	}

	for i, tc := range tests {
		got := topKFrequent(tc.nums, tc.k)
		status := "PASS"
		if !sameFreqSet(got, tc.expected) {
			status = "FAIL"
		}
		fmt.Printf("Case %d (%s) [%s] (nums=%v, k=%d): got=%v, expected=%v \n",
			i+1, status, tc.desc, tc.nums, tc.k, got, tc.expected)
	}
}

// sameFreqSet 因為回傳順序不保證(依實作而異),只驗證回傳的集合是否跟預期一致
func sameFreqSet(got, expected []int) bool {
	if len(got) != len(expected) {
		return false
	}
	gotSet := make(map[int]bool)
	for _, v := range got {
		gotSet[v] = true
	}
	for _, v := range expected {
		if !gotSet[v] {
			return false
		}
	}
	return true
}
