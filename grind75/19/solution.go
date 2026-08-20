package _9

func majorityElement2(nums []int) int {

	freq := make(map[int]int)
	for _, num := range nums {
		freq[num] += 1
	}

	maxCount := len(nums) / 2
	ans := 0
	for num, times := range freq {
		if times > maxCount {
			maxCount = times
			ans = num
		}
	}

	return ans
}

// Boyer-Moore Voting Algorithm
func majorityElement(nums []int) int {
	candidate, count := 0, 0

	for _, num := range nums {
		if count == 0 {
			candidate = num
			count++
		} else if candidate == num {
			count++
		} else {
			count--
		}
	}

	return candidate
}
