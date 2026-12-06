func maxProfit(prices []int) int {
	//have a variable that stores, lowest price data
	// have a bucket that stores the profit.for 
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