package _9

func majorityElementReview(nums []int) int {

	candidate, count := -1, 0

	for _, num := range nums {
		if count == 0 {
			candidate = num
			count++
		} else if num == candidate {
			count++
		} else {
			count--
		}
	}

	return candidate
}
