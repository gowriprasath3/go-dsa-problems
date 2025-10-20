package main

import (
	"fmt"
	"sync"
)

func main() {

	//reverseStringGoRoutine()
	//reverseStringWithoutGoRoutine()

	highestAndLowestFrequency()

}

func highestAndLowestFrequency() {
	var noC int
	fmt.Println("Enter the no of elements in the array")
	fmt.Scanln(&noC)
	arr := make([]int, noC)
	fmt.Println("Enter the elements in the array")

	for i := 0; i < noC; i++ {
		fmt.Scanln(&arr[i])
	}

	hashMap := make(map[int]int, noC)
	for j := 0; j < noC; j++ {
		hashMap[arr[j]]++
	}

	min, max := int(^uint(0)>>1), 0

	for _, r := range hashMap {
		if min > r {
			min = r
		}
		if max < r {
			max = r
		}
	}

	minEle, maxEle := []int{}, []int{}
	for key, val := range hashMap {
		if max == val {
			maxEle = append(maxEle, key)
		}

		if min == val {
			minEle = append(minEle, key)
		}
	}

	fmt.Println("maximum freq elements: ", maxEle)
	fmt.Println("minimum freq elements: ", minEle)
}

func reverseStringWithoutGoRoutine() {
	var noC int
	fmt.Scanln(&noC)
	arr := make([]string, noC)
	for i := 0; i < noC; i++ {
		fmt.Scanln(&arr[i])
	}
	hashMap := make(map[string]int, noC)
	for j := 0; j < noC; j++ {
		hashMap[arr[j]] = hashMap[arr[j]] + 1
	}

	for k := 0; k < 3; k++ {
		fmt.Println("enter a character to search...")
		var w string
		fmt.Scanln(&w)
		fmt.Println("count is: ", hashMap[w])
	}

	fmt.Println(arr)
}

func reverseStringGoRoutine() {
	fmt.Println("Enter the number characters in the array: ")
	var wg sync.WaitGroup
	wg.Add(2)
	go reverseString("hello", &wg)
	go reverseStringWithBestApproach("hello", &wg)
	wg.Wait()

	fmt.Println("done..")
}

func reverseString(str string, wg *sync.WaitGroup) {
	defer wg.Done()
	arr := []rune{}
	for _, r := range str {
		arr = append(arr, r)
	}
	for i := len(arr) - 1; i >= 0; i-- {
		fmt.Printf("%c", arr[i])
	}
	fmt.Println("normal..")
}

func reverseStringWithBestApproach(s string, wg *sync.WaitGroup) {
	defer wg.Done()
	// Convert string to rune slice
	runes := []rune(s)
	n := len(runes)

	// Swap runes in place
	for i := 0; i < n/2; i++ {
		runes[i], runes[n-1-i] = runes[n-1-i], runes[i]
	}

	// Convert back to string
	println("efferective way: ", string(runes))
}
