# 📘 LeetCode 刷題專案（Go）

本專案用於整理與實作 LeetCode 題目，主要以 **Go（Golang）** 為核心語言，並以「**工程化實踐**」的方式進行管理。

本 repo 的目標不只是 AC，而是建立一套 **可長期累積、可重用、可驗證** 的刷題工程結構。

---

## 🎯 專案目標

* 建立 **可重用的資料結構與演算法工具庫**
* 撰寫 **乾淨、可維護、可擴充** 的解法與測試
* 系統化整理題型、解題思路與常見陷阱
* 透過工具與規範，提升刷題的 **穩定度與品質**
* 為技術面試與實戰後端開發打下扎實基礎

---

## 📁 專案結構

```
leetcode/
  README.md
  go.mod
  go.sum

  cmd/
    verify/                  # 一鍵驗證所有題目（CI / local）
      main.go

  internal/
    testutil/                # 測試工具（assert、list / tree 轉換）

  problems/
    0001-two-sum/
      README.md              # 解題思路、複雜度、邊界條件
      solution.go            # 主解法
      solution_test.go       # Table-driven tests

    0003-longest-substring-without-repeating-characters/
      ...
```

---

## 🧠 解題與實作原則

* **每題一個資料夾**，彼此完全獨立
* 每題至少包含：

    * `solution.go`：核心解法
    * `solution_test.go`：table-driven 測試
    * `README.md`：解題思路與重點整理
* 解法需清楚標示：

    * 使用的演算法或技巧
    * 時間 / 空間複雜度
    * 常見陷阱與邊界條件
* 共用邏輯一律抽到 `internal/`，避免重複造輪子

---

## 🧪 測試策略

* 全面使用 **Go 官方 testing framework**
* 採用 **table-driven tests + subtests**
* 常見轉換（array ↔ list / tree）集中於 `internal/testutil`
* 所有題目可透過單一指令驗證

---

## ▶️ 使用方式

### 建立新題目

```bash
./new.sh 238 product-of-array-except-self
```

會自動產生：

```
problems/
  0238-product-of-array-except-self/
    README.md
    solution.go
    solution_test.go
```

---

### 執行單一題目測試

```bash
go test ./problems/0238-product-of-array-except-self -v
```

---

### 執行全部題目測試

```bash
go test ./...
```

或使用驗證入口（並行執行、顯示 ✅/❌ 彙總，適合 CI）：

```bash
go run ./cmd/verify
```

---

## 📂 目錄結構

```
leetcode/
  new.sh               # 建立新題目的腳本
  go.mod

  cmd/
    verify/            # 並行驗證所有題目，輸出 ✅/❌ 彙總
      main.go

  internal/
    testutil/          # 測試工具：AssertEqual、AssertTrue、list/tree 轉換

  problems/
    0001-two-sum/
      solution.go      # 解法
      solution_test.go # Table-driven tests（testutil.AssertEqual + t.Run）
      README.md        # 解題思路、複雜度、邊界條件
    ...
```

---

## ✍️ 撰寫測試的規範

每個測試檔一律使用以下結構：

```go
func TestXxx(t *testing.T) {
    tests := []struct {
        name string
        // input fields...
        want ...
    }{
        {"case name", ...input..., expectedOutput},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            testutil.AssertEqual(t, got, tt.want)
        })
    }
}
```

---

## 🧩 internal 模組說明

### `internal/testutil`

測試輔助工具，例如：

* `AssertEqual / AssertTrue / AssertFalse`
* array ↔ linked list / binary tree 轉換

---

## 📈 後續規劃（持續演進）

* 題型分類（Array / String / Tree / Graph / DP / Greedy…）
* 刷題進度統計與報表工具
* Benchmark / 不同解法效能對比
* 面試高頻題標註與整理
* 常見錯誤與反模式總結

---

