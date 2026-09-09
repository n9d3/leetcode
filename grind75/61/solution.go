package main

import "fmt"

func exist(board [][]byte, word string) bool {
	// TODO: 你自己實作

	var path string
	var dfs func(m, n int) bool
	dfs = func(m, n int) bool {
		if m < 0 || n < 0 || m >= len(board) || n >= len(board[0]) {
			return false
		}
		if board[m][n] == '#' {
			return false
		}
		if board[m][n] == word[len(path)] {
			path += string(board[m][n])
			if path == word {
				return true
			}
			temp := board[m][n]
			board[m][n] = '#'

			found := dfs(m+1, n) || dfs(m-1, n) || dfs(m, n+1) || dfs(m, n-1)

			path = path[:len(path)-1]
			board[m][n] = temp
			return found
		}
		return false
	}

	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[i]); j++ {
			if dfs(i, j) {
				return true
			}
		}
	}

	return false
}

func main() {
	testCases := []struct {
		desc     string
		board    [][]byte
		word     string
		expected bool
	}{
		{
			desc: "一般案例，可以找到",
			board: [][]byte{
				{'A', 'B', 'C', 'E'},
				{'S', 'F', 'C', 'S'},
				{'A', 'D', 'E', 'E'},
			},
			word:     "ABCCED",
			expected: true,
		},
		{
			desc: "需要路徑轉彎",
			board: [][]byte{
				{'A', 'B', 'C', 'E'},
				{'S', 'F', 'C', 'S'},
				{'A', 'D', 'E', 'E'},
			},
			word:     "SEE",
			expected: true,
		},
		{
			desc: "同一格不能重複使用，看起來像存在但實際不行",
			board: [][]byte{
				{'A', 'B', 'C', 'E'},
				{'S', 'F', 'C', 'S'},
				{'A', 'D', 'E', 'E'},
			},
			word:     "ABCB",
			expected: false,
		},
		{
			desc: "單一字元",
			board: [][]byte{
				{'A'},
			},
			word:     "A",
			expected: true,
		},
		{
			desc: "找不到",
			board: [][]byte{
				{'A', 'B'},
				{'C', 'D'},
			},
			word:     "ABCD",
			expected: false,
		},
	}

	for i, tc := range testCases {
		got := exist(tc.board, tc.word)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): board=%v, word=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.board, tc.word, got, tc.expected)
	}
}
