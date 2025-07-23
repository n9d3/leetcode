package leetcode

func maxProfit(prices []int) int {

	minPrice := prices[0]
	maxProf := 0
	for x := 1; x < len(prices); x++ {
		if prices[x] < minPrice {
			minPrice = prices[x]
			continue
		}
		profit := prices[x] - minPrice
		if maxProf < profit {
			maxProf = profit
		}
	}

	return maxProf

}
