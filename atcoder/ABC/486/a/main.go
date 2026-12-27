package main

import "fmt"

func main() {
	var n int
	var s string
	fmt.Scan(&n, &s)

	for i := 0; i < n; i++ {
		if s[i] == 'A' {
			fmt.Print("Alpha ")
		} else if s[i] == 'B' {
			fmt.Print("Bravo ")
		} else {
			fmt.Print("Charlie ")
		}
	}
}
