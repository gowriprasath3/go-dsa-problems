package main

import (
	"fmt"
	"go-practice/DSA/arrays/easy-problems"
)

func main() {
	var n int
	fmt.Println("Enter the number of elements in an array: ")
	fmt.Scan(&n)
	arr := []int{}
	for i := 0; i < n; i++ {
		var ele int
		fmt.Scan(&ele)
		arr = append(arr, ele)
	}

	// easy
	// easy.LargestElementInArray(arr)
	// easy.SecondLargestElementInArray(arr)
	// easy.SecondSmallestElementInArray(arr)
	// easy.CheckArrayIsSorted(arr)
	// easy.RemoveDuplicateInSortedArray(arr)
	// easy.LeftRotateArrayByOne(arr)
	// easy.LeftRotateArrayByNPlaces(arr, 3)
	// easy.RightRotateArrayByNplaces(arr, 3)
	// easy.RightRotateArrayByNplacesOptimal(arr, 3)
	// easy.MoveZerosToEnd(arr)
	// easy.LinearSearch(arr, 5)
	// easy.LeftRotateArrayByNplacesOptimal(arr, 12)

	var m int
	fmt.Println("Enter the number of elements in second array: ")
	fmt.Scan(&m)
	arr2 := []int{}
	for i := 0; i < m; i++ {
		var ele int
		fmt.Scan(&ele)
		arr = append(arr2, ele)
	}
	easy.UninonOfTwoSortedArrays(arr, arr2)
}
