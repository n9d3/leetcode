package _1

func twoSum(nums []int, target int) []int {
	mp := make(map[int]int)
	for idx, num := range nums {
		if j, ok := mp[target-num]; ok {
			return []int{j, idx}
		}
		mp[num] = idx
	}
	return nil
}
