package main

import (
	"fmt"
	"go-practice/DSA/sorting"
)

func main() {
	fmt.Println("starting the program...")

	// sorting algorithms
	// search.BinarySearch(2, []int{2, 1, 5, 3, 4})
	sorting.SelectionSort([]int{2, 1, 5, 3, 4})
	sorting.BubbleSort([]int{2, 1, 5, 3, 4, 10, 20, 15, 60, 35, 33})
	sorting.InsertionSorting([]int{2, 1, 5, 3, 4, 10, 20, 15, 60, 35, 33})
	sorting.MergeSort([]int{2, 1, 5, 3, 4, 10, 20, 15, 60, 35, 33})

	//search algorithms
	// linear search
	// index := search.LinearSearch([]int{2, 1, 5, 3, 4, 10, 20, 15, 60, 35, 33}, 20)
	// if index == -1 {
	// 	fmt.Println("not found")
	// } else {
	// 	fmt.Println("found in the index: ", index)
	// }

	//binary search
	// sortedArr := sorting.MergeSort([]int{2, 1, 5, 3, 4, 10, 20, 15, 60, 35, 33})
	// fmt.Println("sorted arr: ", sortedArr)
	// index := search.LinearSearch(sortedArr, 1)
	// if index == -1 {
	// 	fmt.Println("not found")
	// } else {
	// 	fmt.Println("found in the index: ", index)
	// }

	arr := []int{10, 25, 50, 45, 75, 30}

	firstIdx, secondIdx := findTwoLargestIndexes(arr)

	if firstIdx != -1 {
		fmt.Printf("Highest value: %d at index %d\n", arr[firstIdx], firstIdx)
	}
	if secondIdx != -1 {
		fmt.Printf("Second highest value: %d at index %d\n", arr[secondIdx], secondIdx)
	}

}

func findTwoLargestIndexes(arr []int) (int, int) {
	if len(arr) < 2 {
		return -1, -1 // not enough elements
	}

	first, second := -1, -1

	for i, v := range arr {
		if first == -1 || v > arr[first] {
			// update both first and second
			second = first
			first = i
		} else if (second == -1 || v > arr[second]) && v != arr[first] {
			// update only second
			second = i
		}
	}

	return first, second
}
