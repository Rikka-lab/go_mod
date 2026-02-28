package main

import "fmt"

func printArray(a [10]int) {
	for value, index := range a {
		value, index = index, value
		fmt.Println("index=", index, "value=", value)
	}
}
func printSlice(a []int) {
	for index, value := range a {
		fmt.Println("index=", index, "value=", value)
	}
}
func main1() {
	var myArray1 [10]int
	//var myArray2 [10]int
	//var myArray3 [4]int
	printArray(myArray1)
	mySlice := []int{1, 2, 3, 4}
	mySlice1 := make([]int, 3, 5)
	fmt.Println("---------")
	fmt.Printf("mySlice type= %T\n", mySlice)
	printSlice(mySlice)
	fmt.Println("---------")
	printSlice(mySlice1)

}
