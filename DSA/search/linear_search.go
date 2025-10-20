package search

func LinearSearch(arr []int, s int) int {
	for i := 0; i < len(arr); i++ {
		if s == arr[i] {
			return i
		}
	}
	return -1
}
