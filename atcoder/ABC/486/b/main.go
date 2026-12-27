package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var n, m int
	fmt.Fscan(reader, &n, &m)

	cnt := make(map[int]int)
	for range n {
		var a int
		fmt.Fscan(reader, &a)
		cnt[a]++
	}

	for range m {
		var x, y int
		fmt.Fscan(reader, &x, &y)
		if cnt[x] > 0 {
			cnt[x]--
			cnt[y]++
		}
	}
	ans := make([]int, 0, n)
	for v, c := range cnt {
		for range c {
			ans = append(ans, v)
		}
	}
	slices.Sort(ans)
	fmt.Fprintln(writer, strings.Trim(fmt.Sprint(ans), "[]"))
	fmt.Fprintln(writer)
}
