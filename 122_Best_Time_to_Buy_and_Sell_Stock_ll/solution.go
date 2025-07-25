package leetcode

func maxProfit(prices []int) int {

	/* 使用DP來解問題
	1. dp[i][0]: 第 i 天「不持有股票」時的最大利潤
	2. dp[i][1]: 第 i 天「持有股票」時的最大利潤
	*/

	row := len(prices)
	dp := make([][2]int, row) // 2: 持有、不持有

	dp[0][0] = 0          // 第一天沒買，利潤為 0
	dp[0][1] = -prices[0] // 第一天買入，利潤為 -price

	for i := 1; i < len(prices); i++ {
		// 今天沒持有 = 昨天沒買 或 昨天有買、今天賣了
		dp[i][0] = max(dp[i-1][0], dp[i-1][1]+prices[i])

		// 今天持有 = 昨天就持有 或 昨天沒持有、今天買了
		dp[i][1] = max(dp[i-1][1], dp[i-1][0]-prices[i])
	}

	// 最後一天不持有股票的最大利潤
	return dp[len(prices)-1][0]
}
