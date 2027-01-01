package main

import (
	"fmt"
	"github.com/m1k-2y/onion-mini/internal/frame"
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
	data, err := frame.ReadFrame(inconn)

	if err != nil {
		fmt.Println("Failed to read.")
		return
	}

	fmt.Println(string(data))

	err = frame.WriteFrame(outconn, data)

	if err != nil {
		fmt.Println("Failed to transfer data.")
		return
	}

	//Read echo message
	data, err = frame.ReadFrame(outconn)

	if err != nil {
		fmt.Println("Failed to read.")
		return
	}

	fmt.Println(string(data))

	err = frame.WriteFrame(inconn, data)

	if err != nil {
		fmt.Println("Failed to transfer data.")
		return
	}
}
