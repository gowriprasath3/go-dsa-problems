package search

func BinarySearch(arr []int, s int) int {

	mid := (len(arr) / 2) - 1

	if s >= arr[mid] {
		BinarySearch(arr[mid:], s)
	} else if s < arr[mid] {
		BinarySearch(arr[:mid], s)
	} else if s == arr[mid] {
		return mid
	}
	return -1
}
