package main

import "fmt"

func say() {
	fmt.Println("nihao0")
}
func param1(id string) {
	fmt.Println(id)
}
func param2(id string, user string) {
	fmt.Println("id=", id, "user=", user)
}
func add1(num ...int) {
	var sum int
	for _, i2 := range num {
		sum += i2
	}
	fmt.Println(sum)
	var setnum = func() int {
		sum = 2
		return sum
	}
	fmt.Println(setnum())
}
func re1() {
	return
}
func re2() int {
	return 3
}
func login() {
	fmt.Println("login")
}
func register() {
	fmt.Println("register")
}
func center() {
	fmt.Println("center")
}
func main4() {
	say()
	add1(1, 2, 3, 4, 5)

	fmt.Println("1.登录")
	fmt.Println("2.注册")
	fmt.Println("3.个人")
	var index int
	fmt.Scan(&index)

	var funmap = map[int]func(){
		1: login,
		2: register,
		3: center,
	}
	fun, ok := funmap[index]
	if ok {
		fun()
	}
	// switch index {
	// case 1:
	// 	login()
	// case 2:
	// 	register()
	// case 3:
	// 	center()
	// }
}
