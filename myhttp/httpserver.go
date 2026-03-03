package main

import (
	"net/http"
)

func index(write http.ResponseWriter, request *http.Request) {
	write.Write([]byte("hello,world你好"))
}
func main() {
	http.HandleFunc("/", index)
	http.ListenAndServe("127.0.0.1:80", nil)
}
