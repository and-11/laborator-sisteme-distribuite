package main

import (
	"fmt"
	"os"
	"sync"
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

func afiseaza(id int, x []float64) {
	linie := fmt.Sprintf("Nod %d:", id)
	for k := 0; k < len(x); k++ {
		linie += fmt.Sprintf(" %.4f", x[k])
	}
	fmt.Println(linie)
}

func plan(id int, n int, m int, ecuatie []int, comm_chs [][]chan []float64, stop chan bool, iter_done chan bool, wg *sync.WaitGroup) {
	defer wg.Done()

	x := make([]float64, m)

	norm_sq := 0.0
	for k := 0; k < m; k++ {
		a := float64(ecuatie[k])
		norm_sq += a * a
	}

	for {
		select {
		case <-stop:
			afiseaza(id, x)
			return
		default:
		}

		for j := 0; j < n; j++ {
			if j != id {
				select {
				case comm_chs[id][j] <- x:
				case <-stop:
					afiseaza(id, x)
					return
				}
			}
		}

		z := make([]float64, m)
		for k := 0; k < m; k++ {
			z[k] = x[k]
		}

		for j := 0; j < n; j++ {
			if j != id {
				select {
				case xj := <-comm_chs[j][id]:
					for k := 0; k < m; k++ {
						z[k] += xj[k]
					}
				case <-stop:
					afiseaza(id, x)
					return
				}
			}
		}

		for k := 0; k < m; k++ {
			z[k] /= float64(n)
		}

		if norm_sq != 0 {
			dot := 0.0
			for k := 0; k < m; k++ {
				dot += float64(ecuatie[k]) * z[k]
			}
			factor := (dot - float64(ecuatie[m])) / norm_sq
			for k := 0; k < m; k++ {
				z[k] -= factor * float64(ecuatie[k])
			}
		}

		x = z

		select {
		case iter_done <- true:
		case <-stop:
			afiseaza(id, x)
			return
		}
	}
}

func main() {
	var n, m int
	var ecuatii [][]int

	citire(&n, &m, &ecuatii)
	// fmt.Println(n, m, ecuatii)

	var wg sync.WaitGroup

	comm_chs := make([][]chan []float64, n)
	for i := 0; i < n; i++ {
		comm_chs[i] = make([]chan []float64, n)
		for j := 0; j < n; j++ {
			comm_chs[i][j] = make(chan []float64, 1)
		}
	}

	stop := make(chan bool)
	iter_done := make(chan bool, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go plan(i, n, m, ecuatii[i], comm_chs, stop, iter_done, &wg)
	}

	max_iter := 100000
	for i := 0; i < max_iter*n; i++ {
		<-iter_done
	}
	close(stop)

	wg.Wait()
}
