package main

import (
	"fmt"
)

func calculate(s string) int {
	// TODO: 你自己實作
	var resultStack, signStack []int
	result, sign := 0, 1

	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '+':
			sign = 1
		case '-':
			sign = -1
		case '(':
			resultStack = append(resultStack, result)
			signStack = append(signStack, sign)
			result = 0
			sign = 1
		case ')':
			prevSign := signStack[len(signStack)-1]
			signStack = signStack[:len(signStack)-1]
			prevResult := resultStack[len(resultStack)-1]
			resultStack = resultStack[:len(resultStack)-1]
			result = prevResult + prevSign*result
		case ' ':
			continue
		default:
			num := 0
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				num = num*10 + int(s[i]-'0')
				i++
			}
			i-- // 因為外層for迴圈結束會再i++一次，這裡要先退一步
			result += sign * num
		}
	}

	return result
}

func main() {
	testCases := []struct {
		desc     string
		s        string
		expected int
	}{
		{"一般案例，含括號", "(1+(4+5+2)-3)+(6+8)", 23},
		{"簡單加減", "1 + 1", 2},
		{"含空白與負數運算", " 2-1 + 2 ", 3},
		{"多層巢狀括號", "2-(5-6)", 3},
		{"開頭負號", "-2+ 1", -1},
		{"單一數字", "42", 42},
	}

	for i, tc := range testCases {
		got := calculate(tc.s)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): s=%q => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.s, got, tc.expected)
	}
}
