package main

import (
	"fmt"
	"math"
)

func myAtoi(s string) int {
	// TODO: 你自己實作
	sign := int64(1)
	start := false
	var result int64
	for i := 0; i < len(s); i++ {
		if !start {
			if string(s[i]) == " " {
				continue
			}
			if string(s[i]) == "-" || string(s[i]) == "+" {
				if string(s[i]) == "-" {
					sign = -1
				}
				start = true
				continue
			}
		}

		if s[i] >= '0' && s[i] <= '9' {
			result = result*10 + int64(s[i]-'0')
			if result*sign > math.MaxInt32 {
				return math.MaxInt32
			} else if result*sign < math.MinInt32 {
				return math.MinInt32
			}
			start = true
		} else {
			break
		}
	}

	return int(result * sign)
}

func main() {
	testCases := []struct {
		desc     string
		s        string
		expected int
	}{
		{"一般案例", "42", 42},
		{"前面有空白", "   -42", -42},
		{"數字後面有其他字元，應截斷", "4193 with words", 4193},
		{"開頭不是數字，無法轉換", "words and 987", 0},
		{"超過int32上界，應截斷成MaxInt32", "91283472332", 2147483647},
		{"超過int32下界，應截斷成MinInt32", "-91283472332", -2147483648},
		{"正號開頭", "+1", 1},
		{"多個正負號，非法，只讀到第一個符號後就停止", "+-12", 0},
		{"空字串", "", 0},
		{"前導零", "0032", 32},
	}

	for i, tc := range testCases {
		got := myAtoi(tc.s)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): s=%q => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.s, got, tc.expected)
	}
}
