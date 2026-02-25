package main

import (
	"fmt"
	"math/cmplx"
)

const Pi = 3.14
const (
	big   = 1 << 100
	small = big >> 99
)

func needint(x int) int           { return x*10 + 1 }
func needfloat(x float64) float64 { return x * 0.1 }
func add(x, y int) int {
	return x + y
}
func swap(a, b string) (string, string) {
	return b, a
}
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

var (
	tobe bool       = true
	mx   uint64     = 1<<64 - 1
	z    complex128 = cmplx.Sqrt(-5 + 12i)
)

type ver struct {
	x int
	y int
}

func main() {
	a := make([]int, 3, 5)
	fmt.Println(a, len(a), cap(a))
	fmt.Println(a[2])
	a = append(a, 2)
	var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}
	fmt.Println(pow)
	for i, v := range pow {
		fmt.Println(i, v)
		v = 0
	}
	fmt.Println(pow)
}
