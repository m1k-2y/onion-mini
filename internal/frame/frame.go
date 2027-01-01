package frame

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
)

func WriteFrame(conn net.Conn, data []byte) error {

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

func ReadFrame(conn net.Conn) ([]byte, error) {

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
