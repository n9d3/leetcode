package leetcode

func moveZeroes(nums []int) {

	n := 0
	for m := 0; m < len(nums); m++ {
		if nums[m] != 0 {
			if m != n {
				nums[m], nums[n] = nums[n], nums[m]
			}
			n++
		}
	}
}
