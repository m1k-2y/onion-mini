package frame

import (
	"encoding/binary"
	"net"
	"strings"
	"testing"
)

func sendFrame(conn net.Conn, data []byte, errCh chan error) {
	defer conn.Close()

	err := WriteFrame(conn, data)

	errCh <- err
}

func TestWriteReadFrame(t *testing.T) {
	data := []byte(strings.Repeat("ABCD", 1024))

	conn1, conn2 := net.Pipe()

	defer conn1.Close()
	defer conn2.Close()

	errCh := make(chan error, 1)

	go sendFrame(conn1, data, errCh)

	received, err := ReadFrame(conn2)

	if err != nil {
		t.Fatalf("Receive failed: %v", err)
	}

	if len(data) != len(received) {
		t.Fatalf("Expected %d bytes, got %d", len(data), len(received))
	}

	if string(data) != string(received) {
		t.Fatal("Payload mismatch")
	}

	sendErr := <-errCh

	if sendErr != nil {
		t.Fatalf("Send failed: %v", sendErr)
	}
}

func TestMaxFrameSize(t *testing.T) {
	data := []byte(strings.Repeat("A", 1048576))

	conn1, conn2 := net.Pipe()

	defer conn1.Close()
	defer conn2.Close()

	errCh := make(chan error, 1)

	go sendFrame(conn1, data, errCh)

	received, err := ReadFrame(conn2)

	if err != nil {
		t.Fatalf("Receive failed: %v", err)
	}

	if len(data) != len(received) {
		t.Fatalf("Expected %d bytes, got %d", len(data), len(received))
	}

	if string(data) != string(received) {
		t.Fatal("Payload mismatch")
	}

	sendErr := <-errCh

	if sendErr != nil {
		t.Fatalf("Send failed: %v", sendErr)
	}
}

func send(conn net.Conn, errCh chan error) {
	defer conn.Close()

	_, err := conn.Write([]byte{0, 0})

	if err != nil {
		errCh <- err
		return
	}

	_, err = conn.Write([]byte{0, 5})

	if err != nil {
		errCh <- err
		return
	}

	_, err = conn.Write([]byte("he"))

	if err != nil {
		errCh <- err
		return
	}

	_, err = conn.Write([]byte("llo"))

	if err != nil {
		errCh <- err
		return
	}

	errCh <- nil
}

func TestReadFrameSplit(t *testing.T) {
	conn1, conn2 := net.Pipe()

	defer conn1.Close()
	defer conn2.Close()

	errCh := make(chan error, 1)

	go send(conn1, errCh)

	received, err := ReadFrame(conn2)

	if err != nil {
		t.Fatal(err)
	}

	sendErr := <-errCh

	if sendErr != nil {
		t.Fatalf("Send failed: %v", sendErr)
	}

	if len(received) != 5 {
		t.Fatalf("Expected 5 bytes, got %d", len(received))
	}

	if string(received) != "hello" {
		t.Fatalf("Expected hello, got %q", string(received))
	}
}

func TestWriteFrameTooLarge(t *testing.T) {
	data := []byte(strings.Repeat("A", 1048577))

	conn1, conn2 := net.Pipe()

	defer conn1.Close()
	defer conn2.Close()

	err := WriteFrame(conn1, data)

	if err == nil {
		t.Fatal("Expected size limit error, got nil")
	}

	if err.Error() != "Message too large" {
		t.Fatalf("Unexpected error: %v", err)
	}
}

func sendOversizedHeader(conn net.Conn, errCh chan error) {
	defer conn.Close()

	header := make([]byte, 4)

	binary.BigEndian.PutUint32(header, 1048577)

	_, err := conn.Write(header)

	errCh <- err
}

func TestReadFrameTooLarge(t *testing.T) {
	conn1, conn2 := net.Pipe()

	defer conn1.Close()
	defer conn2.Close()

	errCh := make(chan error, 1)

	go sendOversizedHeader(conn1, errCh)

	received, err := ReadFrame(conn2)

	if err == nil {
		t.Fatal("Expected size limit error, got nil")
	}

	if err.Error() != "Message too large" {
		t.Fatalf("Unexpected error: %v", err)
	}

	if received != nil {
		t.Fatal("Expected nil payload")
	}

	sendErr := <-errCh

	if sendErr != nil {
		t.Fatalf("Send failed: %v", sendErr)
	}
}
