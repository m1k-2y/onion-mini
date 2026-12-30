package main

import (
	"fmt"
	"net"
	"os"
)

func main() {

	if len(os.Args) != 3 {
		fmt.Println("Usage: relay <listenAddr> <nextAddr>")
		return
	}

	//Create listener
	listenAddr := os.Args[1]

	listener, err := net.Listen("tcp", listenAddr)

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
	nextAddr := os.Args[2]

	outconn, err := net.Dial("tcp", nextAddr)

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
