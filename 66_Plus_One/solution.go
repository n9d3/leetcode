package leetcode

func plusOne(digits []int) []int {
	for i := len(digits) - 1; i >= 0; i-- {
		digits[i] += 1
		if digits[i] < 10 {
			return digits
		}
		digits[i] = 0
	}

	// 如果全部進位，例如 999 -> 000，需要在前面加 1
	return append([]int{1}, digits...)
}
