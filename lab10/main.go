package main

import (
	"fmt"
	"os"
	"sync"
)

func nod(id int, infectat bool, n int, adj [][]int, comm_chs [][]chan int, time_ch chan int, done_ch chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	var time int

	for {
		time = <-time_ch

		if time == -100 {
			break
		}

		// trimite
		for j := 0; j < n; j++ {
			if adj[id][j] == 1 {
				val := 0
				if infectat {
					val = 1
				}
				comm_chs[id][j] <- val
			}
		}

		// recv
		for j := 0; j < n; j++ {
			if adj[j][id] == 1 {
				msg := <-comm_chs[j][id]
				if msg == 1 {
					infectat = true
				}
			}
		}

		if infectat == true {
			done_ch <- -1
		} else {
			done_ch <- 0
		}
	}

}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var n, m, start int
	fmt.Fscan(file, &n, &m, &start)

	adj := make([][]int, n)

	for i := 0; i < n; i++ {
		adj[i] = make([]int, n)
	}

	for i := 0; i < m; i++ {
		var x, y int
		fmt.Fscan(file, &x, &y)
		adj[x][y] = 1
		adj[y][x] = 1
	}

	comm_chs := make([][]chan int, n)
	for i := 0; i < n; i++ {
		comm_chs[i] = make([]chan int, n)
		for j := 0; j < n; j++ {
			comm_chs[i][j] = make(chan int, 1)
		}
	}

	time_chs := make([]chan int, n)
	done_chs := make([]chan int, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		time_chs[i] = make(chan int)
		done_chs[i] = make(chan int)
		wg.Add(1)

		infectat := false

		if start == i {
			infectat = true
		}

		go nod(i, infectat, n, adj, comm_chs, time_chs[i], done_chs[i], &wg)
	}

	var pas int
	pas = 1

	for {

		for i := 0; i < n; i++ {
			time_chs[i] <- pas
		}

		rezolvate := 0

		for i := 0; i < n; i++ {

			d := <-done_chs[i]

			if d == -1 {
				rezolvate++
			}

		}

		if rezolvate == n {
			fmt.Println(pas)

			for i := 0; i < n; i++ {

				/// st other
				time_chs[i] <- (-100)
			}

			break
		}

		pas++
	}

	wg.Wait()

	for i := 0; i < n; i++ {
		close(time_chs[i])
	}

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			close(comm_chs[i][j])
		}
	}
}
