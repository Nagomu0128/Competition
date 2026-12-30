package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	// このコードは標準入力と標準出力を用いたサンプルコードです。
	// このコードは好きなように編集・削除してもらって構いません。
	lines := prac_getStdin()

	N, _ := strconv.Atoi(strings.TrimSpace(lines[0]))
	fields := strings.Fields(strings.Join(lines[1:], " "))

	B := make([]int, N)
	pending := make(map[int]int)
	free := make([]int, 0)

	K := 0

	for i := range N {
		a, _ := strconv.Atoi(fields[i])

		if col, ok := pending[a]; ok {
			B[i] = col
			delete(pending, a)
			free = append(free, col)
		} else {
			var col int

			if len(free) > 0 {
				col = free[len(free)-1]
				free = free[:len(free)-1]
			} else {
				K++
				col = K
			}

			pending[a] = col
			B[i] = col
		}
	}

	if len(pending) > 0 {
		fmt.Println(-1)
		return
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	fmt.Fprintln(out, K)
	for i := range N {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprint(out, B[i])
	}

	fmt.Fprintln(out)

}

func prac_getStdin() []string {
	stdin, _ := io.ReadAll(os.Stdin)
	return strings.Split(strings.TrimRight(string(stdin), "\n"), "\n")
}
