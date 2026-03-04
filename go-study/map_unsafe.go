package main

import (
	"fmt"
	"sync"
)

func main12() {
	var maps = sync.Map{}
	go func() {
		for {
			maps.Store(1, "sss")
		}
	}()
	go func() {
		for {
			val, _ := maps.Load(1)
			fmt.Println(val)
		}
	}()
	select {}
}
