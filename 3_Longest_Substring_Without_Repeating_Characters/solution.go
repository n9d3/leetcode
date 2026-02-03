package __Longest_Substring_Without_Repeating_Characters

// 回傳「不含重複字元的最長子字串」長度
func lengthOfLongestSubstring(s string) int {
	// mp 用來記錄每個字元「最後一次出現的位置 index」
	// key: 字元 (byte)，value: index
	mp := make(map[byte]int)

	// mx: 目前找到的最大長度
	// l : sliding window 的左邊界
	mx, l := 0, 0

	// r 為 sliding window 的右邊界，逐字掃描字串
	for r := 0; r < len(s); r++ {

		// 如果 s[r] 曾經出現過
		if _, ok := mp[s[r]]; ok {
			// 將左邊界 l 跳到：
			// - 原本的 l
			// - 或該字元上一次出現位置 + 1
			// 取較大的，避免 l 往回退
			l = maximum(l, mp[s[r]]+1)
		}

		// 更新 s[r] 最後一次出現的位置
		mp[s[r]] = r

		// 更新目前視窗長度，並嘗試刷新最大值
		// 視窗長度 = r - l + 1
		mx = maximum(mx, r-l+1)
	}

	// 回傳最長不重複子字串長度
	return mx
}

// 回傳兩個整數中的較大值
func maximum(i, j int) int {
	if i > j {
		return i
	}
	return j
}
