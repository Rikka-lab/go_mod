package main

import (
	"fmt"
	"time"
)

type singinterface interface {
	sing()
}
type chicken struct {
	name string
}

type cat struct {
	name string
}

func (c chicken) sing() {
	fmt.Println(c.name, "在唱歌")
}
func (c cat) sing() {
	fmt.Println(c.name, "在唱歌")
}
func sing(c singinterface) {
	switch server := c.(type) {
	case chicken:
		fmt.Println(server)
	}
	ch := c.(chicken)
	fmt.Println(ch)
	c.sing()
}
func print1(val any) {
	fmt.Println(val)
}
func main7() {
	t1 := time.Now()
	c := chicken{name: "chicken"}
	fmt.Println(c)
	//d := cat{name: "ca t"}
	sing(c)
	//sing(d)

	fmt.Println(time.Now().Sub(t1).Seconds())

	print1("------------")
	print1(c)

}
