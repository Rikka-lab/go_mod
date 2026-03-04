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

func bs(base int, nums ...int) int {
	total := base
	for _, n := range nums {
		total += n
	}
	return total
}

// a 函数：直接调用 b 进行计算，参数透传
func as(base int, nums ...int) int {
	return bs(base, nums...)
}

func main3() {
	var a [3]int = [3]int{1, 2, 3}
	b := a[0:2]
	c := b
	c = append(c, 4)
	fmt.Println(a, b, c)
	nums := new([5]int)
	fmt.Println(nums[0])
	str := "12"
	var str1 []byte = []byte{'0', '1', '2'}
	str1 = append(str1, " that is a int"...)
	fmt.Println(str, str1, len(str1), cap(str1))
	copy(str1, str)
	fmt.Println(str, str1, len(str1), cap(str1))
	aa := struct{ x int }{x: 1}
	fmt.Println(aa)
	nn := make([]int, 3, 5)
	fmt.Println(as(2, nn...))
}
