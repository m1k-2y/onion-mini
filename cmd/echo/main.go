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

	//Read client message.
	buf := make([]byte, 1024)

	n, err := conn.Read(buf)

	if n > 0 {
		fmt.Println(n)

		fmt.Println(string(buf[:n]))
	}

	if err != nil {
		fmt.Println("Failed to read.")
		return
	}

	//Echo back to client
	written, err := conn.Write(buf[:n])

	if err != nil {
		fmt.Println("Failed to echo back.")
		return
	}

	fmt.Println("Sent bytes: ", written)
}
