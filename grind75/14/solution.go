package main

import "fmt"

/**
 * Forward declaration of isBadVersion API.
 * @param   version   your guess about first bad version
 * @return 	 	      true if current version is bad
 *			          false if current version is good
 * func isBadVersion(version int) bool;
 */

func firstBadVersion(n int) int {
	left, right := 1, n

	for left < right {
		mid := left + (right-left)/2 // 避免溢位的寫法

		if isBadVersion(mid) {
			right = mid
		} else {
			left = mid + 1
		}
	}

	return right
}

// 模擬題目提供的 API，firstBadVersion 從第幾版開始壞掉（由測資決定）
var badVersionStart int

func isBadVersion(version int) bool {
	return version >= badVersionStart
}

func main() {
	testCases := []struct {
		name     string
		n        int
		bad      int
		expected int
	}{
		{
			name:     "範例 1：壞版本在中間",
			n:        5,
			bad:      4,
			expected: 4,
		},
		{
			name:     "範例 2：第一版就壞了",
			n:        5,
			bad:      1,
			expected: 1,
		},
		{
			name:     "範例 3：最後一版才壞",
			n:        5,
			bad:      5,
			expected: 5,
		},
		{
			name:     "範例 4：只有一個版本，且是壞的",
			n:        1,
			bad:      1,
			expected: 1,
		},
		{
			name:     "範例 5：版本數很大",
			n:        2126753390,
			bad:      1702766719,
			expected: 1702766719,
		},
	}

	for _, tc := range testCases {
		badVersionStart = tc.bad
		result := firstBadVersion(tc.n)

		status := "PASS"
		if result != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("[%s] %s\n", status, tc.name)
		fmt.Printf("  n=%d, 實際壞版本=%d, 預期=%d, 實際=%d\n\n", tc.n, tc.bad, tc.expected, result)
	}
}
