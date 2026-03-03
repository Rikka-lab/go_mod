package main

import (
	"fmt"
	"sync"
	"time"
)

var moneychan = make(chan int)

func pay(name string, money int, wait *sync.WaitGroup) {
	time.Sleep(1 * time.Second)
	fmt.Printf("%s start shopping\n", name)
	fmt.Printf("%s end shopping\n", name)

	moneychan <- money

	wait.Done()

}
func main9() {
	var wait sync.WaitGroup
	wait.Add(3)
	t1 := time.Now()
	go pay("a1", 2, &wait)
	go pay("a2", 3, &wait)
	go pay("a3", 4, &wait)
	go func() {
		wait.Wait()
		close(moneychan)
	}()
	for {
		mm, ok := <-moneychan //持续阻塞
		fmt.Println(mm, ok)
		if !ok {
			break
		}
	}

	fmt.Println(time.Since(t1))
}
