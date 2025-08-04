package leetcode

func containsNearbyDuplicate(nums []int, k int) bool {
	indexMap := map[int]int{}

	for i, num := range nums {
		if v, exist := indexMap[num]; exist && i-v <= k {
			return true
		} else {
			indexMap[num] = i
		}
	}

	return false
}
