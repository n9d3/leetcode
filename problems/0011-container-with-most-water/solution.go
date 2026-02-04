package p0011

func maxArea(height []int) int {
	area, l, r := 0, 0, len(height)-1

	for l < r {
		if height[l] < height[r] {
			area = Max(area, (r-l)*height[l])
			l++
		} else {
			area = Max(area, (r-l)*height[r])
			r--
		}
	}
	return area
}

func Max(x, y int) int {
	if x > y {
		return x
	}
	return y
}
