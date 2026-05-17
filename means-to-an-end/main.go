package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net"
)

const insert = int('I')
const query = int('Q')

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		priceBytimestamp := make(map[int32]int32)
		if err != nil {
			log.Fatal(err)
		}
		go handleConnection(conn, priceBytimestamp)
	}
}

func handleConnection(c net.Conn, m map[int32]int32) {

	reader := bufio.NewReader(c)
	defer c.Close()
	for {
		buffer := make([]byte, 9)
		_, err := io.ReadFull(reader, buffer)
		if err != nil {
			return
		}

		cmd := int(buffer[0])
		switch cmd {
		case insert:
			err = handleInsert(buffer, m)
		case query:
			err = handleQuery(buffer, m, c)
		default:
			err = errors.New("Command not valid")

		}
		if err != nil {
			log.Printf("%s", err.Error())
			return
		}
	}

}

func handleQuery(buffer []byte, m map[int32]int32, c net.Conn) error {
	minTimestamp := int32(binary.BigEndian.Uint32(buffer[1:5]))
	maxTimestamp := int32(binary.BigEndian.Uint32(buffer[5:9]))

	var sum int64

	res := make([]byte, 4)
	count := int64(0)
	for ts, price := range m {
		if ts >= minTimestamp && ts <= maxTimestamp {
			sum += int64(price)
			count++
		}
	}
	if minTimestamp > maxTimestamp || count == 0 {
		sum = 0
	} else {
		sum /= count
	}

	binary.BigEndian.PutUint32(res, uint32(int32(sum)))
	_, err := c.Write(res)
	return err

}

func handleInsert(buffer []byte, m map[int32]int32) error {
	timestamp := int32(binary.BigEndian.Uint32(buffer[1:5]))
	price := int32(binary.BigEndian.Uint32(buffer[5:9]))
	_, ok := m[timestamp]
	if ok {
		return errors.New("Price already present")
	}
	m[timestamp] = price
	return nil

}
