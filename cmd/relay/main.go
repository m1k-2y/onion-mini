package main

import (
	"fmt"
	"net"
)

func main() {

	//Create listener
	listener, err := net.Listen("tcp", "127.0.0.1:9001")

	if err != nil {
		fmt.Println("Failed to make listener.")
		return
	}

	defer listener.Close()

	fmt.Println("Waiting for connection.")

	//Create relay inconn
	inconn, err := listener.Accept()

	if err != nil {
		fmt.Println("Failed to make inconn.")
		return
	}

	defer inconn.Close()

	fmt.Println("Client connected.")

	//Create relay outconn
	outconn, err := net.Dial("tcp", "127.0.0.1:9000")

	if err != nil {
		fmt.Println("Failed to connect.")
		return
	}

	defer outconn.Close()

	//Read client message
	buf := make([]byte, 1024)

	n, err := inconn.Read(buf)

	if n > 0 {
		fmt.Println(n)

		fmt.Println(string(buf[:n]))

		//Relay sends data
		written, writeErr := outconn.Write(buf[:n])

		if writeErr != nil {
			fmt.Println("Failed to transfer data.")
			return
		}

		fmt.Println("Sent bytes:", written)
	}

	if err != nil {
		fmt.Println("Failed to read.")
		return
	}

	//Read echo message
	received, err := outconn.Read(buf)

	if received > 0 {
		fmt.Println(received)

		fmt.Println(string(buf[:received]))

		//Relay sends data back
		written, writeErr := inconn.Write(buf[:received])

		if writeErr != nil {
			fmt.Println("Failed to transfer data.")
			return
		}

		fmt.Println("Sent bytes:", written)
	}

	if err != nil {
		fmt.Println("Failed to read.")
		return
	}
}
