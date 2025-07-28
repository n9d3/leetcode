package leetcode

func containsDuplicate(nums []int) bool {
	mp := map[int]bool{}

	for _, num := range nums {
		if _, exists := mp[num]; exists {
			return true
		}
		mp[num] = true
	}
	return false
}
