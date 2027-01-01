package main

import (
	"fmt"
	"github.com/m1k-2y/onion-mini/internal/frame"
	"net"
)

func main() {

	//Create listener
	listener, err := net.Listen("tcp", "127.0.0.1:9000")

	if err != nil {
		fmt.Println("Failed to make listener.")
		return
	}

	defer listener.Close()

	//Create server conn
	fmt.Println("Waiting for connection...")

	conn, err := listener.Accept()

	if err != nil {
		fmt.Println("Failed to make Accept.")
		return
	}

	defer conn.Close()

	fmt.Println("Client connected.")

	//Read client message.
	data, err := frame.ReadFrame(conn)

	if err != nil {
		fmt.Println("Failed to read.")
		return
	}

	fmt.Println(len(data))

	fmt.Println(string(data))

	//Echo back to client
	err = frame.WriteFrame(conn, data)

	if err != nil {
		fmt.Println("Failed to echo back.")
		return
	}
}
