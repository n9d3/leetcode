package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var sb strings.Builder
	for _, str := range strs {
		sb.WriteString(fmt.Sprintf("%d#%s", len(str), str))
	}
	return sb.String()
}

func (s *Solution) Decode(encoded string) []string {
	var result []string
	index, lastIdx := 0, 0
	for index < len(encoded) {
		hashIdx := lastIdx
		for encoded[hashIdx] != '#' {
			hashIdx++
		}
		num, _ := strconv.Atoi(encoded[lastIdx:hashIdx])
		result = append(result, encoded[hashIdx+1:hashIdx+num+1])
		index = hashIdx + num + 1
		lastIdx = index
	}

	return result
}

type testCase struct {
	desc string
	strs []string
}

func main() {
	tests := []testCase{
		{desc: "基本案例", strs: []string{"lint", "code", "love", "you"}},
		{desc: "空字串陣列", strs: []string{}},
		{desc: "含空字串元素", strs: []string{"", "abc", ""}},
		{desc: "單一元素", strs: []string{"hello"}},
		{desc: "元素本身含特殊字元(冒號/井號)", strs: []string{"a:b", "c#d", "e:f#g"}},
		{desc: "全部都是空字串", strs: []string{"", "", ""}},
		{desc: "前一段內容結尾剛好是數字(邊界測試)", strs: []string{"ab12", "cd"}},
		{desc: "多段皆以數字結尾", strs: []string{"x9", "y8", "z"}},
		{desc: "含數字字元(測試長度前綴不被混淆)", strs: []string{"123", "4", "56789"}},
		{desc: "單一空字串陣列", strs: []string{""}},
		{desc: "長度為兩位數以上(測試長度解析不能只讀一位)", strs: []string{"this is exactly ten chars", "short"}},
		{desc: "字串內容剛好是數字加井號(測試不會被誤判成長度前綴)", strs: []string{"1#", "22#abc"}},
		{desc: "混合長字串與短字串", strs: []string{"a", "this is a much longer string with many characters", "bb"}},
		{desc: "字串內容全是數字", strs: []string{"0", "10", "100"}},
	}

	s := Solution{}
	for i, tc := range tests {
		encoded := s.Encode(tc.strs)
		decoded := s.Decode(encoded)
		status := "PASS"
		if !sameStrings(decoded, tc.strs) {
			status = "FAIL"
		}
		fmt.Printf("Case %d (%s) [%s] (strs=%v): encoded=%q, decoded=%v \n",
			i+1, status, tc.desc, tc.strs, encoded, decoded)
	}
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
