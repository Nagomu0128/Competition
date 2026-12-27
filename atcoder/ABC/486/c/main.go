package main

import "fmt"

func main() {
	var n, k int
	var s string

	fmt.Scan(&n, &k, &s)
	cnt := 0

	for i := range n {
		if ((i+k >= n)&&(s[i] == 'o')) || ((s[i] == 'o')&&(s[i+k] == '.')) {
			cnt++
		}
	}
	fmt.Println(cnt)
}
