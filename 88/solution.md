# **Solution: Merge Sorted Array**

Problem #88, Merge sorted array, includes taking two arrays with varying lengths and merging them together in non-decreasing order. I have to put all numbers into `nums1`, sorted. And of-coarse just like the other array manipulation problems, its in-place so no returning a new array etc. 

I decided to go with the comparative option, two pointer fingers moving independantly. My code is not of the finest, and I realised how much simpler this could have been my simply reusing the variables I had, instead of creating `j`, `i`, `nums` and others. But hey, I'll slap it on the '*Revisit*' list and re-do it when its not a monday morning.

### **Solution Code:**
```go 
package main

import "fmt"

func main() {
	nums1, nums2 := []int{1, 2, 3, 0, 0, 0}, []int{2, 5, 6}
	m, n := 3, 3
	merge(nums1, m, nums2, n)
	fmt.Println(nums1)
}

func merge(nums1 []int, m int, nums2 []int, n int) {
	nums := make([]int, 0)
	i, j := 0, 0
	for i < m && j < n {
		if nums1[i] < nums2[j] {
			nums = append(nums, nums1[i])
			i++

		} else {
			nums = append(nums, nums2[j])
			j++
		}
	}
	nums = append(nums, nums1[i:m]...)
	nums = append(nums, nums2[j:n]...)
	copy(nums1, nums)
}

``` 