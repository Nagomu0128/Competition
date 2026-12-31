package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"container/heap"
)

type Edge struct {
	to int
	cost int64
}

type Item struct {
	node int
	dist int64
}

// 優先度付きキューの構造定義
type PriorityQueue []Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].dist < pq[j].dist
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(Item))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

// ダイクストラ法
func dijkstra(
	graph [][]Edge,
 	start, goal int,
	blocked []bool,
	) int64 {
	const INF int64 = 1 << 60

	dist := make([]int64, len(graph))

	for i := range dist {
		dist[i] = INF
	}

	dist[start] = 0

	pq := &PriorityQueue{}
	heap.Init(pq)
	heap.Push(pq, Item{node: start, dist: 0})

	for pq.Len() > 0 {
		current := heap.Pop(pq).(Item)

		if current.dist > dist[current.node] {
			continue
		}
		if current.node == goal {
			return current.dist
		}

		for _, edge := range graph[current.node] {
			if blocked[edge.to] {
				continue
			}

			newDist := current.dist + edge.cost

			if newDist < dist[edge.to] {
				dist[edge.to] = newDist
				heap.Push(pq, Item{
					node: edge.to,
					dist: newDist,
			})
			}
		}
	}
	return -1
}


func main() {
	// このコードは標準入力と標準出力を用いたサンプルコードです。
	// このコードは好きなように編集・削除してもらって構いません。
	lines := getStdin()

	var N, M int
	fmt.Sscan(lines[0], &N, &M)

	graph := make ([][]Edge, N+1)

	for i := 1; i <= M; i++ {
		var u, v int
		var t int64
		fmt.Sscan(lines[i], &u, &v, &t)

		graph[u] = append(graph[u], Edge{to: v, cost: t})
		graph[v] = append(graph[v], Edge{to: u, cost: t})
	}

	var S, K int
	fmt.Sscan(lines[M+1], &S, &K)

	A := make([]int, K)
	reader := strings.NewReader(lines[M+2])
	for i := 0; i < K; i++ {
		fmt.Fscan(reader, &A[i])
	}

	blocked := make([]bool, N+1)
	for _, city := range A {
		blocked[city] = true
	}

	var total int64
	current := S

	for _, goal := range A {
		blocked[goal] = false

		dist := dijkstra(graph, current, goal, blocked)

		if dist == -1 {
			fmt.Println(-1)
			return
		}

		total += dist
		current = goal
	}

	fmt.Println(total)
}

func getStdin() []string {
	stdin, _ := io.ReadAll(os.Stdin)
	return strings.Split(strings.TrimRight(string(stdin), "\n"), "\n")
}
