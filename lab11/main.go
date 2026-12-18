package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

func citire(n *int, m *int, ecuatii *[][]int) {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	fmt.Fscan(file, n, m)

	*ecuatii = make([][]int, *n)
	for i := 0; i < *n; i++ {
		(*ecuatii)[i] = make([]int, *m+1)
	}

	for i := 0; i < *n; i++ {
		for j := 0; j < *m+1; j++ {
			fmt.Fscan(file, &(*ecuatii)[i][j])
		}
	}
}

func plan(run *bool, ecuatii [][]int, comm_chs [][]chan []int, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		if *run == true {
			break
		}


		
	}
}

func main() {
	var n, m int
	var ecuatii [][]int

	citire(&n, &m, &ecuatii)
	// fmt.Println(n, m, ecuatii)

	var wg sync.WaitGroup

	comm_chs := make([][]chan []int, n)
	for i := 0; i < n; i++ {
		comm_chs[i] = make([]chan []int, m)
		for j := 0; j < m; j++ {
			comm_chs[i][j] = make(chan []int, 1)
		}
	}

	keep_going := make([]bool, n)

	for i := 0; i < n; i++ {
		go plan(keep_going[i], ecuatii, comm_chs, wg)
	}

	time.Sleep(5 * time.Second)

	for i := 0; i < n; i++ {
		keep_going[i] = true
	}

	wg.Wait()
}
