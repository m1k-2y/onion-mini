package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
)

func writeFrame(conn net.Conn, data []byte) error {

	if len(data) > 1048576 {
		return errors.New("Message too large")
	}

	msgLen := uint32(len(data))

	header := make([]byte, 4)

	binary.BigEndian.PutUint32(header, msgLen)

	_, err := conn.Write(header)

	if err != nil {
		return err
	}

	_, err = conn.Write(data)

	if err != nil {
		return err
	}

	return nil
}

func readFrame(conn net.Conn) ([]byte, error) {

	header := make([]byte, 4)

	_, err := io.ReadFull(conn, header)

	if err != nil {
		return nil, err
	}

	msgLen := binary.BigEndian.Uint32(header)

	if msgLen > 1048576 {
		return nil, errors.New("Message too large")
	}

	payload := make([]byte, msgLen)

	_, err = io.ReadFull(conn, payload)

	if err != nil {
		return nil, err
	}

	return payload, nil
}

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
