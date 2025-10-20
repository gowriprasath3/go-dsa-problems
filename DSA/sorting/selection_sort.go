package sorting

import "fmt"

func SelectionSort(arr []int) {

	n := len(arr)

	for i := 0; i < n-1; i++ {
		// Assume the min is the first element
		minIndex := i

		// Find the smallest element in the remaining unsorted array
		for j := i + 1; j < n; j++ {
			if arr[j] < arr[minIndex] {
				minIndex = j
			}
		}

		// Swap if we found a smaller element
		if minIndex != i {
			arr[i], arr[minIndex] = arr[minIndex], arr[i]
		}
	}

	fmt.Println("selection sort: ", arr)

}
