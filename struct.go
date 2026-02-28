package main

import (
	"fmt"
)

type student struct {
	class
	name string
}
type class struct {
	name string
	age  string
	pa   string
}

func (s student) study() {
	fmt.Printf("%s正在学习", s.name)
}
func (s student) info() {
	fmt.Printf("%s的班级是%s", s.name, s.class.name)
}
func (c class) study1() {
	fmt.Printf("\n%s正在上课", c.name)
}

const x int = 1

func main6() {
	c1 := class{name: "sss"}
	s1 := student{class: c1, name: "11"}
	s1.study()
	s1.info()
	c1.study1()
	s1.study1()
}
