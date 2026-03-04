package main

import "fmt"

func main2() {
	var mp = map[string]string{
		"1": "22",
		"2": "33",
	}
	fmt.Println(mp)
	fmt.Println(mp["2"])
	value, ok := mp["3"]
	fmt.Println(value, ok)
	delete(mp, "2")
}
