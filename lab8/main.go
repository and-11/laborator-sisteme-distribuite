package main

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

	propaga := func(val int) {
		x = val
		ack := make(chan int, n) // cu buffer
		for i := 1; i < n; i++ {
			chs[i] <- Message{tip: "W3", val: x, reply: ack}
		}
		for i := 1; i < n; i++ {
			<-ack
		}
	}

	for msg := range chs[id] {
		switch msg.tip {
		case "R":
			msg.reply <- x

		case "W1":
			if id == 0 {
				propaga(msg.val)
				msg.reply <- 1
			} else {
				primReply := make(chan int, 1)
				chs[0] <- Message{tip: "W2", val: msg.val, reply: primReply}

				done := false
				for !done {
					select {
					case <-primReply:
						done = true
					case m := <-chs[id]:
						if m.tip == "W3" {
							x = m.val
							m.reply <- 1
						}
					}
				}
				msg.reply <- 1
			}

		case "W2":
			propaga(msg.val)
			msg.reply <- 1

		case "W3":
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

	for i := 0; i < m; i++ {
		var op string
		var id, val int
		fmt.Fscan(file, &op, &id)

		reply := make(chan int)
		if op == "R" {
			chs[id] <- Message{tip: "R", reply: reply}
			fmt.Println(<-reply)
		} else if op == "W" {
			fmt.Fscan(file, &val)
			chs[id] <- Message{tip: "W1", val: val, reply: reply}
			<-reply
		}
	}

	for i := 0; i < n; i++ {
		close(chs[i])
	}

	wg.Wait()
}
