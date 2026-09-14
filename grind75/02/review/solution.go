package main

import "fmt"

func isValid(s string) bool {
	dic := map[byte]byte{
		')': '(',
		']': '[',
		'}': '{',
	}
	if len(s)%2 != 0 {
		return false
	}

	var stack []byte
	for i := 0; i < len(s); i++ {
		if v, exist := dic[s[i]]; exist {
			if len(stack) == 0 || stack[len(stack)-1] != v {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, s[i])
		}
	}

	return true
}

func main() {
	cases := []struct {
		desc     string
		input    string
		expected bool
	}{
		{"基本括號配對", "()", true},
		{"三種括號混合正確巢狀", "()[]{}", true},
		{"巢狀括號正確", "{[]}", true},
		{"括號順序錯誤", "(]", false},
		{"開頭就是右括號", ")(", false},
		{"只有左括號", "(((", false},
		{"只有右括號", ")))", false},
		{"巢狀但配對錯誤", "([)]", false},
		{"空字串", "", true},
		{"單一右括號", "]", false},
		{"單一左括號", "(", false},
		{"長度為奇數提前判斷", "(()", false},
		{"深層巢狀正確", "((()))", true},
		{"深層巢狀混合正確", "{[()()]}", true},
	}

	for i, c := range cases {
		got := isValid(c.input)
		fmt.Printf("Case %d [%s] (%s): 輸入=%v => got=%v, expected=%v\n",
			i+1, c.desc, boolResult(got == c.expected), c.input, got, c.expected)
	}
}

func boolResult(pass bool) string {
	if pass {
		return "PASS"
	}
	return "FAIL"
}
