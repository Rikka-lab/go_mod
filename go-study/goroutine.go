package main

import (
	"fmt"
	"sync"
	"time"
)

func shopping(name string, wait *sync.WaitGroup) {
	fmt.Printf("%s start shopping\n", name)
	time.Sleep(1 * time.Second)
	fmt.Printf("%s end shopping\n", name)
	wait.Done()
}
func main8() {
	var wait sync.WaitGroup
	wait.Add(3)
	t1 := time.Now()
	go shopping("a1", &wait)
	go shopping("a2", &wait)
	go shopping("a3", &wait)
	wait.Wait()
	fmt.Println(time.Since(t1))
}
