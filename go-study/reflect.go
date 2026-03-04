package main

import (
	"fmt"
	"reflect"
)

// 类型判断
func gettype(obj any) {
	t := reflect.TypeOf(obj)
	switch t.Kind() {
	case reflect.String:
		fmt.Println("string")
	case reflect.Int:
		fmt.Println("int")
	}
}

// get value
func getvalue(obj any) {
	v := reflect.ValueOf(obj)
	switch v.Kind() {
	case reflect.String:
		fmt.Println("string", v.String())
	case reflect.Int:
		fmt.Println("int", v.Int())
	}
}
func setvalue(obj, value any) {
	v1 := reflect.ValueOf(obj)
	v2 := reflect.ValueOf(value)
	if v1.Elem().Kind() != v2.Kind() {
		return
	}
	switch v1.Elem().Kind() {
	case reflect.String:
		v1.Elem().SetString(value.(string))
	case reflect.Int:
		v1.Elem().SetInt(v2.Int())
	}
}

type mystring string

type stu struct {
	Is   bool
	Age  int
	Name string `json:"name"`
}

func (stu) call() {
	fmt.Println("3")
}
func ParseJson(obj any) {
	v := reflect.ValueOf(obj)
	t := reflect.TypeOf(obj)
	for i := 0; i < v.NumField(); i++ {
		ty := t.Field(i)
		fmt.Println(ty.Name, ty.Tag)
		fmt.Println(v.Field(i))
	}
}
func main() {
	s := stu{Is: true, Age: 21, Name: "222"}
	ParseJson(s)
	// getvalue("12")
	// getvalue(12)
	// var name mystring
	// var age int
	// setvalue(&name, "22")
	// setvalue(&age, 22)
	// fmt.Println(name, age)
}
