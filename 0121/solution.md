# **Solution: Best Time to Buy and Sell Stock**

An exiting problem, LeetCode:121 covers a sort of backtesting program that takes an array of *market prices* over a range of days. To solve the question, I must track the best profit, while treating every day as a sell day against the lowest so-far-price. But I'll also have to make sure we cant go backwards, since you cant sell a stock you havent yet bought.

One thing that tripped me up as I was finishing up, sure that I was done; the low starting at the zero value caused these to never be price lower that the low. I dont know why I didnt consider this, or why it took unnecisarily long time to realise it was the cause of a faulty output. The solution was to simply start the low at the first `price` in the array, as shown below.

### **Solution Code:**
```go
func maxProfit(prices []int) int {
	low, maxProf := prices[0], 0
	for _, price := range prices {
		if price < low {
			low = price
		}
		prof := price - low
		if prof > maxProf {
			maxProf = prof
		}
	}
	return maxProf
}
```