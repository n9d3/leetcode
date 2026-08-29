package _1

func twoSumReview(nums []int, target int) []int {
	mp := make(map[int]int)
	for idx, num := range nums {
		if i, ok := mp[target-num]; ok {
			return []int{i, idx}
		}
		mp[num] = idx
	}
	return nil
}
