package main

import (
	"fmt"
	"strconv"
)

func evalRPN(tokens []string) int {
	// TODO: 你自己實作
	var stack []int

	for _, token := range tokens {
		num, err := strconv.Atoi(token)
		if err == nil {
			stack = append(stack, num)
		} else {
			num1 := stack[len(stack)-2]
			num2 := stack[len(stack)-1]
			stack = stack[0 : len(stack)-2]
			if token == "+" {
				stack = append(stack, num1+num2)
			} else if token == "-" {
				stack = append(stack, num1-num2)
			} else if token == "*" {
				stack = append(stack, num1*num2)
			} else {
				stack = append(stack, num1/num2)
			}
		}
	}

	return stack[0]

}

func main() {
	testCases := []struct {
		desc     string
		tokens   []string
		expected int
	}{
		{"一般案例，加乘", []string{"2", "1", "+", "3", "*"}, 9},
		{"含負數與除法", []string{"4", "13", "5", "/", "+"}, 6},
		{"複雜案例，多運算符", []string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"}, 22},
		{"單一數字", []string{"5"}, 5},
		{"含負數操作數", []string{"-2", "3", "*"}, -6},
		{"除法需無條件捨去（truncate）", []string{"7", "2", "/"}, 3},
	}

	for i, tc := range testCases {
		got := evalRPN(tc.tokens)

		status := "PASS"
		if got != tc.expected {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): tokens=%v => got=%d, expected=%d\n",
			i+1, status, tc.desc, tc.tokens, got, tc.expected)
	}
}
