package sorting

import "fmt"

func InsertionSorting(arr []int) {

	fmt.Println("unsorted array...", arr)

	for i := 0; i < len(arr)-1; i++ {
		for j := i + 1; j > 0; j-- {
			if arr[j] < arr[j-1] {
				arr[j], arr[j-1] = arr[j-1], arr[j]
			} else {
				break
			}
		}
	}

	// for i := 1; i < len(arr); i++ {
	// 	key := arr[i]
	// 	j := i - 1
	// 	for j >= 0 && key < arr[j] {
	// 		fmt.Println("=======>", arr[j], arr[j+1])
	// 		arr[j+1] = arr[j]
	// 		j--
	// 	}
	// 	fmt.Println("==============")
	// 	arr[j+1] = key
	// }
	fmt.Println("insertion sort...", arr)
}
