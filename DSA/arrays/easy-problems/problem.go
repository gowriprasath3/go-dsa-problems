package easy

import "fmt"

//brute-force
func LargestElementInArray(arr []int) {
	max := 0
	for i := 0; i < len(arr); i++ {
		if arr[i] > max {
			max = arr[i]
		}
	}
	fmt.Println("the largest element in the array is: ", max)
}

//optimal
func SecondLargestElementInArray(arr []int) {
	max := arr[0]
	secondMax := -1
	for i := 0; i < len(arr); i++ {
		if arr[i] > max {
			secondMax = max
			max = arr[i]
		} else if arr[i] > secondMax && arr[i] > max {
			secondMax = arr[i]
		}
	}
	fmt.Println("first max is:", max)
	fmt.Println("second max is: ", secondMax)

}

//optimal
func SecondSmallestElementInArray(arr []int) {
	smallest := arr[0]
	secondSmallest := int(^uint(0) >> 1)
	fmt.Println("initial second smallest: ", secondSmallest)
	for i := 1; i < len(arr); i++ {
		if arr[i] < smallest {
			secondSmallest = smallest
			smallest = arr[i]
		} else if arr[i] < secondSmallest && arr[i] > smallest {
			secondSmallest = arr[i]
		}
	}
	fmt.Println("first smallest is:", smallest)
	fmt.Println("second smallest is: ", secondSmallest)
}

func CheckArrayIsSorted(arr []int) {
	for i := 0; i < len(arr)-1; i++ {
		if arr[i] <= arr[i+1] {
			continue
		} else {
			fmt.Println("Array is not in a sorted order...")
			return
		}
	}
	fmt.Println("Array is sorted...")
}

func RemoveDuplicateInSortedArray(arr []int) {
	one := 0
	two := one + 1
	for i := 0; i < len(arr)-1; i++ {
		if arr[one] != arr[two] {
			arr[one+1] = arr[two]
			one++
			two++
		} else if arr[one] == arr[two] {
			two++
		}
	}
	fmt.Println("no of unique elements in an array: ", one+1)
}

//brute-force
func LeftRotateArrayByOne(arr []int) {
	first := arr[0]
	for i := 1; i < len(arr); i++ {
		arr[i-1] = arr[i]
	}
	arr[len(arr)-1] = first
	fmt.Println(arr)
}

//brute-force
func LeftRotateArrayByNPlaces(arr []int, n int) {
	newArr := []int{}
	n = n % 10
	for j := 0; j < n; j++ {
		newArr = append(newArr, arr[j])
	}

	for i := n; i < len(arr); i++ {
		arr[i-n] = arr[i]
	}

	for k := 0; k < len(newArr); k++ {
		arr[(len(arr)-n)+k] = newArr[k]
	}

	fmt.Println("modified arr: ", arr)
}

// optimal
func LeftRotateArrayByNplacesOptimal(arr []int, n int) {
	d := n % 10
	arr = reverseArray(arr, 0, d-1)
	arr = reverseArray(arr, d, len(arr)-1)
	arr = reverseArray(arr, 0, len(arr)-1)
	fmt.Println("left rotated array: ", arr)
}

func reverseArray(arr []int, start int, end int) []int {
	for start < end {
		arr[start], arr[end] = arr[end], arr[start]
		start++
		end--
	}
	return arr
}

//brute-force
func RightRotateArrayByNplaces(arr []int, n int) {
	tempArr := []int{}
	n = n % 10
	// take the last n elements and store it in the temp array
	for i := len(arr) - n; i < len(arr); i++ {
		tempArr = append(tempArr, arr[i])
	}

	//rotate the original array by n places
	for j := len(arr) - n - 1; j >= 0; j-- {
		arr[j+n] = arr[j]
	}

	//place the first n element into the original array
	for k := 0; k < n; k++ {
		arr[k] = tempArr[n-1-k]
	}

	fmt.Println("modified right rotated array: ", arr)
}

func RightRotateArrayByNplacesOptimal(arr []int, n int) {
	n = n % 10
	arr = reverseArray(arr, len(arr)-n, len(arr)-1)
	fmt.Println("step 1", arr)
	arr = reverseArray(arr, 0, len(arr)-n-1)
	fmt.Println("step 2", arr)
	arr = reverseArray(arr, 0, len(arr)-1)
	fmt.Println("modified optimal right rotated array", arr)
}

func MoveZerosToEnd(arr []int) {
	first := 0
	last := len(arr) - 1

	for first < last {
		if arr[first] == 0 && arr[last] != 0 {
			arr[first], arr[last] = arr[last], arr[first]
			last--
			first++
		} else if arr[first] == 0 && arr[last] == 0 {
			last--
		} else {
			first++
		}
	}
	fmt.Println(arr)
}

func LinearSearch(arr []int, searchEle int) {
	indexes := []int{}
	for i := 0; i < len(arr); i++ {
		if searchEle == arr[i] {
			indexes = append(indexes, i+1)
		}
	}

	if len(indexes) == 0 {
		fmt.Println("search element not found..")
	} else {
		fmt.Println("element found in the indexes: ", indexes)
	}
}

func UninonOfTwoSortedArrays(arr1 []int, arr2 []int) {
	first := 0
	second := 0
	unionArrays := []int{}
	for first < len(arr1) && second < len(arr2) {
		if arr1[first] < arr2[second] {
			first++
		} else if arr2[second] < arr1[first] {
			second++
		} else if arr1[first] == arr2[second] {
			unionArrays = append(unionArrays, arr1[first])
			first++
			second++
		} else {
			first++
		}
	}
	fmt.Println("union arrrays: ", unionArrays)
}
