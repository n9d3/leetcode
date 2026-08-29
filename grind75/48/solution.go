package main

import (
	"fmt"
	"reflect"
	"sort"
)

func accountsMerge(accounts [][]string) [][]string {
	// TODO: 你自己實作
	parent := make(map[string]string)
	name := make(map[string]string)

	var find func(string) string
	find = func(x string) string {
		if parent[x] != x {
			parent[x] = find(parent[x]) // 路徑壓縮：順便把沿途的節點都指向最頂端的代表
		}
		return parent[x]
	}
	var union func(string, string)
	union = func(x string, y string) {
		rootX := find(x)
		rootY := find(y)
		if rootX != rootY {
			parent[rootX] = rootY
		}
	}

	for _, account := range accounts {
		mails := account[1:]
		for i, mail := range mails {
			if _, exist := name[mail]; !exist {
				name[mail] = account[0]
			}
			if _, exist := parent[mail]; !exist {
				parent[mail] = mail
			}
			if i > 0 {
				union(mails[i], mails[i-1])
			}
		}
	}

	groups := make(map[string][]string)
	for email := range parent {
		root := find(email)
		groups[root] = append(groups[root], email)
	}

	var result [][]string
	for _, group := range groups {
		sort.Strings(group)
		n := name[group[0]]
		temp := append([]string{n}, group...)
		result = append(result, temp)
	}

	return result
}

// 輔助函式：正規化結果以便比較（每個帳戶內的email排序，帳戶名稱保留在第一位，整體再排序）
func normalize(accounts [][]string) [][]string {
	result := make([][]string, len(accounts))
	for i, acc := range accounts {
		name := acc[0]
		emails := append([]string{}, acc[1:]...)
		sort.Strings(emails)
		result[i] = append([]string{name}, emails...)
	}
	sort.Slice(result, func(i, j int) bool {
		return fmt.Sprint(result[i]) < fmt.Sprint(result[j])
	})
	return result
}

func main() {
	testCases := []struct {
		desc     string
		accounts [][]string
		expected [][]string
	}{
		{
			desc: "一般案例，需合併同一人的多個帳戶",
			accounts: [][]string{
				{"John", "johnsmith@mail.com", "john_newyork@mail.com"},
				{"John", "johnsmith@mail.com", "john00@mail.com"},
				{"Mary", "mary@mail.com"},
				{"John", "johnnybravo@mail.com"},
			},
			expected: [][]string{
				{"John", "john00@mail.com", "john_newyork@mail.com", "johnsmith@mail.com"},
				{"Mary", "mary@mail.com"},
				{"John", "johnnybravo@mail.com"},
			},
		},
		{
			desc: "同名但email完全不同，不應合併",
			accounts: [][]string{
				{"David", "David0@mail.com"},
				{"David", "David1@mail.com"},
			},
			expected: [][]string{
				{"David", "David0@mail.com"},
				{"David", "David1@mail.com"},
			},
		},
		{
			desc: "單一帳戶",
			accounts: [][]string{
				{"Alex", "alex@mail.com"},
			},
			expected: [][]string{
				{"Alex", "alex@mail.com"},
			},
		},
		{
			desc: "多個帳戶透過中間的email鏈狀相連",
			accounts: [][]string{
				{"Alex", "a1@mail.com", "a2@mail.com"},
				{"Alex", "a2@mail.com", "a3@mail.com"},
				{"Alex", "a3@mail.com", "a4@mail.com"},
			},
			expected: [][]string{
				{"Alex", "a1@mail.com", "a2@mail.com", "a3@mail.com", "a4@mail.com"},
			},
		},
	}

	for i, tc := range testCases {
		got := accountsMerge(tc.accounts)

		status := "PASS"
		if !reflect.DeepEqual(normalize(got), normalize(tc.expected)) {
			status = "FAIL"
		}

		fmt.Printf("Case %d [%s] (%s): accounts=%v => got=%v, expected=%v\n",
			i+1, status, tc.desc, tc.accounts, got, tc.expected)
	}
}
