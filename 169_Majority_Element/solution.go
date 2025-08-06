package leetcode

func majorityElement(nums []int) int {
	freq := map[int]int{}
	maj := len(nums) / 2
	for _, num := range nums {
		freq[num]++
		if freq[num] > maj {
			return num
		}
	}
	return 0
}

// Boyer-Moore
func majorityElement1(nums []int) int {
	candidate, count := 0, 0
	for _, num := range nums {
		if count == 0 {
			candidate = num
		}
		if num == candidate {
			count++
		} else {
			count--
		}
	}
	return candidate
}
