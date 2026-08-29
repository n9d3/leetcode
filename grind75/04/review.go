package main

func maxProfitReview(prices []int) int {
	if len(prices) == 0 {
		return 0
	}

	minPrice, maxPro := prices[0], 0

	for x := 1; x < len(prices); x++ {
		if prices[x] < minPrice {
			minPrice = prices[x]
			continue
		}
		profit := prices[x] - minPrice
		maxPro = max(maxPro, profit)
	}

	return maxPro
}
