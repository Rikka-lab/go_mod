package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:12345")
	if err != nil {
		fmt.Println("连接服务端失败:", err)
		return
	}
	defer conn.Close()
	fmt.Println("已连接到服务端，输入消息（输入 exit 退出）")

	// 启动一个 goroutine 专门接收服务端发来的消息
	go func() {
		reader := bufio.NewReader(conn)
		for {
			msg, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("与服务端的连接已断开")
				return
			}
			fmt.Print("服务端说: " + msg)
		}
	}()

	// 主 goroutine 负责读取用户输入并发送
	inputReader := bufio.NewReader(os.Stdin)
	for {
		// 读取用户输入（包括换行符）
		text, err := inputReader.ReadString('\n')
		if err != nil {
			fmt.Println("读取输入错误:", err)
			break
		}
		// 如果用户输入 exit，则关闭连接并退出
		if text == "exit\n" {
			fmt.Println("退出客户端")
			break
		}
		// 发送给服务端
		_, err = conn.Write([]byte(text))
		if err != nil {
			fmt.Println("发送失败:", err)
			break
		}
	}
}
