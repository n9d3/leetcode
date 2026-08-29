package main

import "fmt"

type TimeMap struct {
	// TODO: 你自己設計欄位
	mp map[string][]record
}

type record struct {
	value     string
	timestamp int
}

func Constructor() TimeMap {
	// TODO: 你自己實作
	var tm TimeMap
	tm.mp = make(map[string][]record)
	return tm
}

func (t *TimeMap) Set(key string, value string, timestamp int) {
	// TODO: 你自己實作
	t.mp[key] = append(t.mp[key], record{
		value:     value,
		timestamp: timestamp,
	})
}

func (t *TimeMap) Get(key string, timestamp int) string {
	// TODO: 你自己實作

	if len(t.mp[key]) != 0 {
		left, right := 0, len(t.mp[key])-1
		var value string
		for left <= right {
			mid := left + (right-left)/2
			if t.mp[key][mid].timestamp <= timestamp {
				value = t.mp[key][mid].value
				left = mid + 1
			} else if t.mp[key][mid].timestamp > timestamp {
				right = mid - 1
			}
		}
		return value
	}

	return ""
}

func main() {
	type op struct {
		desc      string
		action    string // "Set", "Get"
		key       string
		value     string
		timestamp int
		expected  string // 只有 Get 需要看這個
	}

	testCases := []struct {
		desc string
		ops  []op
	}{
		{
			desc: "一般案例，LeetCode官方範例",
			ops: []op{
				{"set foo/bar at t=1", "Set", "foo", "bar", 1, ""},
				{"get foo at t=1 應為 bar", "Get", "foo", "", 1, "bar"},
				{"get foo at t=3（無新資料，沿用t=1的值）應為 bar", "Get", "foo", "", 3, "bar"},
				{"set foo/bar2 at t=4", "Set", "foo", "bar2", 4, ""},
				{"get foo at t=4 應為 bar2", "Get", "foo", "", 4, "bar2"},
				{"get foo at t=5 應為 bar2", "Get", "foo", "", 5, "bar2"},
			},
		},
		{
			desc: "查詢時間早於任何set，應回傳空字串",
			ops: []op{
				{"set a/1 at t=5", "Set", "a", "1", 5, ""},
				{"get a at t=3（早於任何set）應為空字串", "Get", "a", "", 3, ""},
			},
		},
		{
			desc: "同一個key多次set，需要找到不晚於timestamp的最新值",
			ops: []op{
				{"set k/v1 at t=1", "Set", "k", "v1", 1, ""},
				{"set k/v2 at t=3", "Set", "k", "v2", 3, ""},
				{"set k/v3 at t=5", "Set", "k", "v3", 5, ""},
				{"get k at t=4（應為t=3的v2）", "Get", "k", "", 4, "v2"},
				{"get k at t=5（剛好t=5）", "Get", "k", "", 5, "v3"},
				{"get k at t=100（應為最新的v3）", "Get", "k", "", 100, "v3"},
			},
		},
		{
			desc: "查詢不存在的key",
			ops: []op{
				{"get unknown at t=1（key不存在）應為空字串", "Get", "unknown", "", 1, ""},
			},
		},
	}

	for i, tc := range testCases {
		tm := Constructor()
		fmt.Printf("Case %d (%s):\n", i+1, tc.desc)
		for _, o := range tc.ops {
			switch o.action {
			case "Set":
				tm.Set(o.key, o.value, o.timestamp)
				fmt.Printf("  %s: Set(%q,%q,%d)\n", o.desc, o.key, o.value, o.timestamp)
			case "Get":
				got := tm.Get(o.key, o.timestamp)
				status := "PASS"
				if got != o.expected {
					status = "FAIL"
				}
				fmt.Printf("  [%s] %s: Get(%q,%d) => got=%q, expected=%q\n", status, o.desc, o.key, o.timestamp, got, o.expected)
			}
		}
	}
}
