package leetcode

func twoSum(nums []int, target int) []int {

	for index, _ := range nums {
		for x := index + 1; x < len(nums); x++ {
			if nums[index]+nums[x] == target {
				return []int{index, x}
			}
		}
	}

	return nil
}
