package leetcode

func canConstruct(ransomNote string, magazine string) bool {
	freq := map[byte]int{}

	for i := 0; i < len(magazine); i++ {
		ch := magazine[i] // ch 是 byte
		freq[ch]++
	}

	// 檢查 ransomNote
	for i := 0; i < len(ransomNote); i++ {
		ch := ransomNote[i]
		if freq[ch] == 0 { // 不存在或已用完
			return false
		}
		freq[ch]--
	}

	return true
}
