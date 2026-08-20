package _0

import "strings"

// Input: a = "11", b = "1"
// Output: "100"
func addBinary2(a string, b string) string {

	i, j := len(a)-1, len(b)-1
	carry := 0
	result := ""

	for i >= 0 || j >= 0 || carry > 0 {
		aBit, bBit := 0, 0
		if i >= 0 {
			aBit = int(a[i] - '0')
		}
		if j >= 0 {
			bBit = int(b[j] - '0')
		}
		switch aBit + bBit + carry {
		case 0:
			result = "0" + result
			carry = 0
		case 1:
			result = "1" + result
			carry = 0
		case 2:
			result = "0" + result
			carry = 1
		case 3:
			result = "1" + result
			carry = 1
		}
		i--
		j--
	}

	return result
}

// 效能優化

func addBinary(a string, b string) string {

	i, j := len(a)-1, len(b)-1
	carry := 0

	var sb strings.Builder
	for i >= 0 || j >= 0 || carry > 0 {
		aBit, bBit := 0, 0
		if i >= 0 {
			aBit = int(a[i] - '0')
		}
		if j >= 0 {
			bBit = int(b[j] - '0')
		}
		switch aBit + bBit + carry {
		case 0:
			sb.WriteByte('0')
			carry = 0
		case 1:
			sb.WriteByte('1')
			carry = 0
		case 2:
			sb.WriteByte('0')
			carry = 1
		case 3:
			sb.WriteByte('1')
			carry = 1
		}
		i--
		j--
	}

	result := []byte(sb.String())
	for l, r := 0, len(result)-1; l < r; l, r = l+1, r-1 {
		result[l], result[r] = result[r], result[l]
	}

	return string(result)
}
