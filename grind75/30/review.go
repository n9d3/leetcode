package main

import "sort"

func threeSumReview(nums []int) [][]int {
	result := make([][]int, 0)
	sort.Slice(nums, func(i, j int) bool {
		return nums[i] < nums[j]
	})

	for x := 0; x < len(nums); x++ {
		if x > 0 && nums[x] == nums[x-1] {
			continue
		}

		left, right := x+1, len(nums)-1
		for left < right {
			if nums[x]+nums[left]+nums[right] > 0 {
				right--
			} else if nums[x]+nums[left]+nums[right] < 0 {
				left++
			} else {
				result = append(result, []int{nums[x], nums[left], nums[right]})
				left++
				right--
				for left < right && nums[left] == nums[left-1] {
					left++
				}
				for left < right && nums[right] == nums[right+1] {
					right--
				}
			}
		}
	}

	return result
}
