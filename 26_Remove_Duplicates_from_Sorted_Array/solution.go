package leetcode

/*
slow: 負責新的不重複值
fast: 掃描整個陣列
*/
func removeDuplicates(nums []int) int {

	if len(nums) == 0 {
		return 0
	}

	slow := 0
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] != nums[slow] {
			slow++
			nums[slow] = nums[fast]
		}
	}
	return slow + 1

}
