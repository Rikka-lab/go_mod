package main

func awaitAdd(time int) func(...int) int {
	return func(num ...int) int {
		var sum int
		for _, i := range num {
			sum += i
		}
		return sum
	}
}
func main5() {

}
