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
