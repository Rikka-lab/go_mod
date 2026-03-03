package main

import (
	"errors"
	"fmt"
	"runtime/debug"
)

func read() {
	defer func() {
		err := recover()
		fmt.Println(err)
		fmt.Println(string(debug.Stack()))

	}()
	var list []int = []int{1, 2}
	fmt.Println(list[2])
	fmt.Printf("1")
}
func div(a int, b int) (res int, err error) {
	if b == 0 {
		err = errors.New("不能为0")
		return
	}
	res = a / b
	return
}
func server() error {
	res, err := div(2, 0)
	if err != nil {
		return err
	}
	res++
	return err
}
func main100() {
	read()
}
