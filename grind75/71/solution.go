package main

import "fmt"

func ladderLength(beginWord string, endWord string, wordList []string) int {
	// TODO: 你自己實作
	wordMap := make(map[string]struct{}, len(wordList))
	for _, word := range wordList {
		wordMap[word] = struct{}{}
	}

	var result int
	queue := []string{beginWord}
	for len(queue) > 0 {
		layerSize := len(queue)
		for x := 0; x < layerSize; x++ {
			word := queue[x]
			if word == endWord {
				return result + 1
			}
			for i := 0; i < len(word); i++ {
				origin := word[i]
				for j := 0; j < 26; j++ {
					temp := []byte(word)
					if byte('a'+j) != origin {
						temp[i] = byte('a' + j)
						if _, ok := wordMap[string(temp)]; ok {
							delete(wordMap, string(temp))
							queue = append(queue, string(temp))
						}
					}
				}
			}
		}
		queue = queue[layerSize:]
		result++
	}

	return 0
}

func main() {
	testCases := []struct {
		desc      string
		beginWord string
		endWord   string
		wordList  []string
		expected  int
	}{
		{"一般案例", "hit", "cog", []string{"hot", "dot", "dog", "lot", "log", "cog"}, 5},
		{"endWord不在字典裡，無解", "hit", "cog", []string{"hot", "dot", "dog", "lot", "log"}, 0},
		{"beginWord跟endWord只差一個字母", "a", "c", []string{"a", "b", "c"}, 2},
		{"無法轉換", "hot", "dog", []string{"hot", "dog"}, 0},
		{"起點終點相同", "hit", "hit", []string{"hot"}, 1},
	}

	for i, tc := range testCases {
		got := ladderLength(tc.beginWord, tc.endWord, tc.wordList)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): begin=%q, end=%q, wordList=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.beginWord, tc.endWord, tc.wordList, got, tc.expected)
	}
}
