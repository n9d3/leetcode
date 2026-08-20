package _8

func search(nums []int, target int) int {
	left, right := 0, len(nums)-1

	for left <= right {
		mid := left + (right-left)/2 // 避免溢位的寫法

		if nums[mid] == target {
			return mid // 找到了，回傳 index
		} else if nums[mid] < target {
			left = mid + 1 // target 在右半邊，捨棄左半邊（含 mid）
		} else {
			right = mid - 1 // target 在左半邊，捨棄右半邊（含 mid）
		}
	}

	return -1 // 找不到
}
