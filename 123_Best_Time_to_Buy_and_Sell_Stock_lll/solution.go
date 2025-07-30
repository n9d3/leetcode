package leetcode

// maxProfit 計算最多可以完成 2 次交易的股票最大利潤
// prices[i] 表示第 i 天股票的價格
func maxProfit(prices []int) int {

	if len(prices) == 0 {
		return 0
	}

	n := len(prices)
	k := 2 // 最多交易次數（LeetCode 123 題固定為 2）

	// dp[i][j][s] 定義：
	// i 表示第 i 天 (0-index)
	// j 表示最多已經可以進行 j 次交易 (0~k)
	// s 表示當天是否持股: 0 = 不持股, 1 = 持股
	//
	// dp[i][j][0] = 第 i 天，最多 j 次交易，不持股的最大利潤
	// dp[i][j][1] = 第 i 天，最多 j 次交易，持股的最大利潤
	dp := make([][3][2]int, n) // n x (k+1) x 2

	// 初始化第 0 天
	for j := 0; j <= k; j++ {
		dp[0][j][0] = 0          // 第 0 天不持股，利潤為 0
		dp[0][j][1] = -prices[0] // 第 0 天買入，利潤為 -prices[0]
	}

	// 狀態轉移
	for i := 1; i < n; i++ {
		for j := 1; j <= k; j++ { // 交易次數至少為 1 才有意義
			// 不持股狀態
			// 1) 昨天不持股，今天什麼都不做
			// 2) 昨天持股，今天賣掉
			dp[i][j][0] = max(dp[i-1][j][0], dp[i-1][j][1]+prices[i])

			// 持股狀態
			// 1) 昨天持股，今天什麼都不做
			// 2) 昨天不持股，今天買入（完成一次交易，消耗 j-1 的交易次數）
			dp[i][j][1] = max(dp[i-1][j][1], dp[i-1][j-1][0]-prices[i])
		}
	}

	// 最後一天最大利潤一定是「不持股」狀態（持股代表還沒賣出）
	return dp[n-1][k][0]
}
