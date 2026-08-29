package main

func maxSubArrayReview(nums []int) int {
	maxSum := nums[0]
	cur := 0

	for x := 0; x < len(nums); x++ {
		cur += nums[x]
		maxSum = max(maxSum, cur)
		if cur < 0 {
			cur = 0
		}
	}

	return maxSum
}
