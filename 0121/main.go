package main

import "fmt"

func main() {
	fmt.Println(maxProfit([]int{7, 1, 5, 3, 6, 4}))
	fmt.Println(maxProfit([]int{7, 6, 4, 3, 1}))
}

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
