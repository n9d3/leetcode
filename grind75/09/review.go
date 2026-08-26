package main

func floodFillReview(image [][]int, sr int, sc int, color int) [][]int {

	originColor := image[sr][sc]
	if color == originColor {
		return image
	}

	var dfs func(r, c int)
	dfs = func(r, c int) {
		if r < 0 || c < 0 || r >= len(image) || c >= len(image[0]) {
			return
		}

		if image[r][c] == originColor {
			image[r][c] = color
		} else {
			return
		}

		dfs(r+1, c)
		dfs(r-1, c)
		dfs(r, c+1)
		dfs(r, c-1)
	}

	dfs(sr, sc)

	return image
}
