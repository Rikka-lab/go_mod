package main

import (
	"bufio"
	"fmt"
	"os"
)

func main222() {
	file, err := os.Open("data/key.ini")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	buf := bufio.NewScanner(file)
	buf.Split(bufio.ScanWords)
	var index int
	for buf.Scan() {
		index++
		fmt.Println(index, buf.Text())
	}

	// for {
	// 	var data = make([]byte, 12)
	// 	n, err := file.Read(data)
	// 	if err == io.EOF {
	// 		break
	// 	}
	// 	fmt.Println(string(data)[:n])
	// }

	// data, err := os.ReadFile("data/key.ini")
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// fmt.Println(string(data))
}
