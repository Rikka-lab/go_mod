package main

import (
	"encoding/json"
	"fmt"
)

type num interface {
	int | int8 | int16 | int32 | uint
}
type user struct {
	Name string
}
type response[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

func plus[T num](n1, n2 T) T {
	return n1 + n2
}
func myprint[T int | uint, K string](n1 T, n2 K) {

}

type myslice[T int | string] []T

var mysl = myslice[int]{1, 2, 3}

func main101() {
	// res := response[user]{
	// 	Code: 0,
	// 	Msg:  "11",
	// 	Data: user{
	// 		name:"22",
	// 	},
	// }
	// dat, _ := json.Marshal(res)
	var res response[user]
	json.Unmarshal([]byte(`{"code":0,"msg":"11","data":{"name":"22"}}`), &res)
	fmt.Println(res)
}
