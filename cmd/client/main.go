package main

import (
	"fmt"
	"net"
)

func main() {

	//Connect to the server.
	conn, err := net.Dial("tcp", "127.0.0.1:9001")

	if err != nil {
		fmt.Println("Failed to connect.")
		return
	}

	defer conn.Close()

	fmt.Println("Server connected.")

	msg := "hi"

	//Client sends data.
	n, err := conn.Write([]byte(msg))

	if err != nil {
		fmt.Println("Failed to transfer data.")
		return
	}

	fmt.Println("Sent bytes: ", n)

	//Read echo server message.
	buf := make([]byte, 1024)

	received, err := conn.Read(buf)

	if received > 0 {
		fmt.Println(received)

		fmt.Println(string(buf[:received]))
	}

	if err != nil {
		fmt.Println("Failed to read.")

		return
	}
}
