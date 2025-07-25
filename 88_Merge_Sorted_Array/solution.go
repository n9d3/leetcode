package leetcode

func merge(nums1 []int, m int, nums2 []int, n int) {

	p1 := m - 1    // 指向 nums1 中最後一個有效數字。
	p2 := n - 1    // 指向 nums2 最後一個數字。
	p := m + n - 1 // 指向 nums1 最末尾（要開始填值的地方）。

	for p2 >= 0 {
		if p1 >= 0 && nums1[p1] >= nums2[p2] {
			nums1[p] = nums1[p1]
			p1--
		} else {
			nums1[p] = nums2[p2]
			p2--
		}
		p--
	}
}
