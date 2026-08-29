package main

func updateMatrixReview(mat [][]int) [][]int {
	result := make([][]int, len(mat))
	for i := range result {
		result[i] = make([]int, len(mat[i]))
	}

	var queue [][]int
	for m, set := range mat {
		for n, num := range set {
			if num == 0 {
				result[m][n] = 0
				queue = append(queue, []int{m, n})
			} else {
				result[m][n] = -1
			}
		}
	}
	directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for len(queue) > 0 {
		r, c := queue[0][0], queue[0][1]
		queue = queue[1:]

		for _, dir := range directions {
			nr, nc := r+dir[0], c+dir[1]
			if nr < 0 || nr > len(mat)-1 || nc < 0 || nc > len(mat[0])-1 {
				continue
			} else if result[nr][nc] != -1 {
				continue
			} else {
				result[nr][nc] = result[r][c] + 1
				queue = append(queue, []int{nr, nc})
			}
		}

	}

	return result

}
