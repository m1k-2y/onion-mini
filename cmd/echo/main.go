package main

import (
	"fmt"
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
}
