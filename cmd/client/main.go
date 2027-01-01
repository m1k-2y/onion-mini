package main

import (
	"fmt"
	"github.com/m1k-2y/onion-mini/internal/frame"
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
	err = frame.WriteFrame(conn, []byte(msg))

	if err != nil {
		fmt.Println("Failed to transfer data.")
		return
	}

	//Read echo server message.
	data, err := frame.ReadFrame(conn)

	if err != nil {
		fmt.Println("Failed to read.")

		return
	}

	fmt.Println(string(data))
}
