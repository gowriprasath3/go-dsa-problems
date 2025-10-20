package main

import "fmt"

func main() {
	// var i int
	// fmt.Print("(user gives value):")
	// fmt.Scanln(&i)
	// fmt.Println(i)
	// Pattern3(5)
	Pattern12(4)
}

func Pattern12(n int) {
	for i := 1; i <= (2*n)-1; i++ {
		for j := 1; j <= (2*n)-1; j++ {
			// if j == i {
			fmt.Print(n - i + 1)
			// }
		}
		fmt.Println("")
	}
}

func Pattern11(n int) {
	// E
	// D E
	// C D E
	// B C D E
	// A B C D E
	for i := 1; i <= n; i++ {
		for ch := rune('A') + rune(n-i); ch <= rune('A')+rune(n-1); ch++ {
			fmt.Printf("%c ", ch)
		}
		fmt.Println("")
	}
}

func Pattern10(n int) {
	// 	   A
	//    ABA
	//   ABCBA
	//  ABCDCBA
	// ABCDEDCBA
	for i := 0; i < n; i++ {
		//space
		for j := i + 1; j < n; j++ {
			fmt.Print(" ")
		}
		//letter
		for ch := rune('A'); ch <= rune('A')+rune(i); ch++ {
			fmt.Printf("%c", ch)
		}
		for ch := rune('A') + rune(i-1); ch >= rune('A'); ch-- {
			fmt.Printf("%c", ch)
		}
		//space
		for j := i + 1; j < n; j++ {
			fmt.Print(" ")
		}
		fmt.Println("")
	}
}

func Pattern9(n int) {
	// A
	// B B
	// C C C
	// D D D D
	// E E E E E
	for i := 0; i < n; i++ {
		j := rune('A') + rune(i)
		for ch := 0; ch <= i; ch++ {
			fmt.Printf("%c ", j)
		}
		fmt.Println("")
	}
}

func Pattern8(n int) {
	// A
	// A B
	// A B C
	// A B C D
	// A B C D E
	for i := 0; i < n; i++ {
		for ch := rune('A'); ch <= rune('A')+rune(i); ch++ {
			fmt.Printf("%c ", ch)
		}
		fmt.Println("")
	}
}

func Pattern7(n int) {
	// A B C D E
	// A B C D
	// A B C
	// A B
	// A
	for i := 0; i < n; i++ {
		for ch := rune('A'); ch <= rune('A')+rune(n-i-1); ch++ {
			fmt.Printf("%c ", ch)
		}
		fmt.Println("")
	}

}

func Pattern6(n int) {
	// 1
	// 2 3
	// 4 5 6
	// 7 8 9 10
	num := 0
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			num = num + 1
			fmt.Print(num, " ")
		}
		fmt.Println("")
	}
}

func Pattern5(n int) {
	// 1        1
	// 12      21
	// 123    321
	// 1234  4321
	// 1234554321
	for i := 0; i < n; i++ {
		//numbers
		for j := 0; j < i+1; j++ {
			fmt.Print(j + 1)
		}
		//space
		for j := 0; j < 2*(n-i-1); j++ {
			fmt.Print(" ")
		}
		//numbers
		for j := i + 1; j > 0; j-- {
			fmt.Print(j)
		}
		fmt.Println("")
	}
}

func Pattern1(n int) {

	// *********
	//  *******
	//   *****
	//    ***
	//     *

	for i := 0; i < n; i++ {
		//space
		for j := 0; j < i; j++ {
			fmt.Print(" ")
		}
		//stars
		for j := 0; j < ((n-i)*2)-1; j++ {
			fmt.Print("*")
		}
		//space
		for j := 0; j < i; j++ {
			fmt.Print(" ")
		}
		fmt.Println("")
	}
}

func Pattern2(n int) {

	//     *
	//    ***
	//   *****
	//  *******
	// *********

	for i := 0; i < n; i++ {
		//space
		for j := 0; j < (n-i)-1; j++ {
			fmt.Print(" ")
		}
		//stars
		for j := 0; j < (i*2)+1; j++ {
			fmt.Print("*")
		}
		//space
		for j := 0; j < (n-i)-1; j++ {
			fmt.Print(" ")
		}
		fmt.Println("")
	}
}

func Pattern3(n int) {
	// 	1
	// 01
	// 101
	// 0101
	// 10101
	for i := 0; i < n; i++ {
		for j := 0; j < i+1; j++ {
			if (i+j)%2 != 0 {
				print("0")
			} else {
				print("1")
			}
		}
		fmt.Println("")
	}
}

func Pattern4(n int) {
	// *
	// **
	// ***
	// ****
	// *****
	// ****
	// ***
	// **
	// *
	for i := 1; i <= 2*n; i++ {
		var stars int
		stars = i
		if i > 5 {
			stars = 2*n - i
		}
		for j := 0; j < stars; j++ {
			fmt.Print("*")
		}
		fmt.Println("")
	}
}
