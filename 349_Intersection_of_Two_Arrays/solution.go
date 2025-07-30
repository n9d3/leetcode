package leetcode

func intersection(nums1 []int, nums2 []int) []int {
	seen := make(map[int]bool)

	for _, num := range nums1 {
		if _, exist := seen[num]; !exist {
			seen[num] = true
		}
	}

	res := []int{}
	used := make(map[int]bool)

	for _, num := range nums2 {
		if seen[num] && !used[num] {
			res = append(res, num)
			used[num] = true
		}
	}

	return res
}
