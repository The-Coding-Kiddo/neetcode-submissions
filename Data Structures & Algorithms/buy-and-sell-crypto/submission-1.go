func maxProfit(prices []int) int {
	lowest := prices[0]
	var profit int
	for _, n := range prices {
		if n < lowest {
			lowest = n
		} else if n - lowest > profit {
			profit = n - lowest
		}
	} 
	return profit
}