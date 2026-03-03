package main

import (
	"bufio"
	"fmt"
	"net"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("新客户端连接：", conn.RemoteAddr())

	// 循环读取客户端发送的数据
	reader := bufio.NewReader(conn)
	for {
		// 读取一行数据（以 '\n' 为结束符）
		message, err := reader.ReadString('\n')
		if err != nil {
			// 客户端关闭连接或发生其他错误时退出
			fmt.Println("客户端断开:", err)
			break
		}
		// 打印收到的消息
		fmt.Printf("收到来自 %s 的消息: %s", conn.RemoteAddr(), message)

		// 将消息原样返回给客户端（echo）
		_, err = conn.Write([]byte("服务端回复: " + message))
		if err != nil {
			fmt.Println("发送失败:", err)
			break
		}
	}
}

func main() {
	addr, err := net.ResolveTCPAddr("tcp", "127.0.0.1:12345")
	if err != nil {
		fmt.Println("地址解析失败:", err)
		return
	}
	listener, err := net.ListenTCP("tcp", addr)
	if err != nil {
		fmt.Println("监听失败:", err)
		return
	}
	fmt.Println("服务端已启动，等待连接...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("接受连接失败:", err)
			continue
		}
		// 每个客户端开启一个 goroutine 处理
		go handleConnection(conn)
	}
}
