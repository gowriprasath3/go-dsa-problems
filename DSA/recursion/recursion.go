package main

var count int = 0

func fibanacci(n int) int {
	if n <= 1 {
		return 1
	}
	return fibanacci(n-1) + fibanacci(n-2)
}

func printSomethingNTimes(n int) {
	if count == n {
		return
	}
	count++
	println("something...")
	printSomethingNTimes(n)
}

var i int = 1

func print1ToN(n int) {
	if i > n {
		return
	}
	println(i)
	i = i + 1
	print1ToN(n)
}

func printNto1(n int) {
	if n < 1 {
		return
	}
	println(n)
	n = n - 1
	printNto1(n)
}

func checkPalindrome(i int, value string, len int) bool {
	if i >= len/2 {
		return true
	}

	if value[i] != value[len-i-1] {
		return false
	}
	return checkPalindrome(i+1, value, len)

}

func factorialOfN(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorialOfN(n-1)
}

func main() {
	// printSomethingNTimes(10)
	// sprint1ToN(10)
	// printNto1(10)
	// println("isPalindrome: ", checkPalindrome(0, "madam", len("madam")))
	// println("fibannaci: ", fibanacci(5))
	println("factorialOfN: ", factorialOfN(5))

	// to-do
	// GCD
	// RECURSION REVISION
	// SUB ARRAY IN RECURSION
	// check prime

}
