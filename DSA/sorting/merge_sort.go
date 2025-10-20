package sorting

import "fmt"

func MergeSort(arr []int) []int {
	fmt.Println("unsorted Array...", arr)
	sortedArr := splitArray(arr)
	fmt.Println("sorted Array...", sortedArr)
	return sortedArr
}

func splitArray(arr []int) []int {
	if len(arr) == 1 {
		return arr
	} else {
		return merge(splitArray(arr[:(len(arr)/2)]), splitArray(arr[len(arr)/2:]))
	}
}

func merge(a []int, b []int) []int {
	i := 0
	j := 0
	c := []int{}

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			c = append(c, a[i])
			i++
		} else {
			c = append(c, b[j])
			j++
		}
	}
	// append leftovers
	c = append(c, a[i:]...)
	c = append(c, b[j:]...)
	return c
}
