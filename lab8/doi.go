package doi

import (
	"fmt"
	"os"
	"sync"
)

type Message struct {
	tip   string
	val   int
	reply chan int
}

func nod(id, n int, chs []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	x := 0
	prim := 0

	for msg := range chs[id] {
		switch msg.tip {
		case "R":
			msg.reply <- x

		case "W1":
			if id != prim {
				r := make(chan int)
				chs[prim] <- Message{tip: "W2", reply: r}
				x = <-r
				for i := 0; i < n; i++ {
					if i != id {
						r2 := make(chan int)
						chs[i] <- Message{tip: "PRIM", val: id, reply: r2}
						<-r2
					}
				}
				prim = id
			}
			x = msg.val
			msg.reply <- 1

		case "W2":
			msg.reply <- x

		case "PRIM":
			prim = msg.val
			msg.reply <- 1

		case "SYNC":
			ack := make(chan int, n)
			for i := 0; i < n; i++ {
				if i != id {
					chs[i] <- Message{tip: "W4", val: x, reply: ack}
				}
			}
			for i := 1; i < n; i++ {
				<-ack
			}
			msg.reply <- 1

		case "W4":
			x = msg.val
			msg.reply <- 1
		}
	}
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var n, m int
	fmt.Fscan(file, &n, &m)

	chs := make([]chan Message, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		chs[i] = make(chan Message)
		wg.Add(1)
		go nod(i, n, chs, &wg)
	}

	prim := 0

	for i := 0; i < m; i++ {
		var op string
		var id, val int
		fmt.Fscan(file, &op)

		reply := make(chan int)
		if op == "R" {
			fmt.Fscan(file, &id)
			chs[id] <- Message{tip: "R", reply: reply}
			fmt.Println(<-reply)
		} else if op == "W" {
			fmt.Fscan(file, &id, &val)
			chs[id] <- Message{tip: "W1", val: val, reply: reply}
			<-reply
			prim = id
		} else if op == "SYNC" {
			chs[prim] <- Message{tip: "SYNC", reply: reply}
			<-reply
		}
	}

	for i := 0; i < n; i++ {
		close(chs[i])
	}

	wg.Wait()
}
