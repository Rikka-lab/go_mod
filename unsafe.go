package main

import (
	"fmt"
	"sync"
)

var sum int
var lock sync.Mutex

func add11() {
	lock.Lock()
	for range 10000 {
		sum++
	}
	lock.Unlock()
	w.Done()
}
func sub11() {
	lock.Lock()
	for range 10000 {
		sum--
	}
	lock.Unlock()
	w.Done()
}

var w sync.WaitGroup

func main10() {
	w.Add(2)
	go add11()
	go sub11()
	w.Wait()
	fmt.Println(sum)
}
