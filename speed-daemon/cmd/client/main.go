package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"
)

const addr = "localhost:8080"

func main() {
	var wg sync.WaitGroup

	wg.Add(4)

	go client(&wg)
	go camera1(&wg)
	go camera2(&wg)
	go dispatcher(&wg)

	wg.Wait()
}

func client(wg *sync.WaitGroup) {
	defer wg.Done()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("client error:", err)
		return
	}
	defer conn.Close()

	// IAmCamera{road:123, mile:8, limit:60}
	msg := []byte{
		0x40,
		0x00, 0x00,
		0x00, 0x0A,
	}

	conn.Write(msg)

	fmt.Println("client connected")
	time.Sleep(500 * time.Millisecond)

	buf := make([]byte, 1024)

	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println("dispatcher read error:", err)
		return
	}
	fmt.Printf("dispatcher received %d bytes:\n%x\n", n, buf[:n])

}

func camera1(wg *sync.WaitGroup) {
	defer wg.Done()

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("camera1 error:", err)
		return
	}
	defer conn.Close()

	// IAmCamera{road:123, mile:8, limit:60}
	msg := []byte{
		0x80,
		0x00, 0x7b,
		0x00, 0x08,
		0x00, 0x3c,
	}

	conn.Write(msg)

	fmt.Println("camera1 connected")

	time.Sleep(500 * time.Millisecond)

	sendPlate(conn, "UN1X", 0)

	time.Sleep(2 * time.Second)
}

func camera2(wg *sync.WaitGroup) {
	defer wg.Done()

	time.Sleep(200 * time.Millisecond)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("camera2 error:", err)
		return
	}
	defer conn.Close()

	// IAmCamera{road:123, mile:9, limit:60}
	msg := []byte{
		0x80,
		0x00, 0x7b,
		0x00, 0x09,
		0x00, 0x3c,
	}

	conn.Write(msg)

	fmt.Println("camera2 connected")

	time.Sleep(500 * time.Millisecond)

	sendPlate(conn, "UN1X", 45)

	time.Sleep(2 * time.Second)
}

func dispatcher(wg *sync.WaitGroup) {
	defer wg.Done()

	time.Sleep(100 * time.Millisecond)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("dispatcher error:", err)
		return
	}
	defer conn.Close()

	// IAmDispatcher{roads:[123]}
	msg := []byte{
		0x81,
		0x01,
		0x00, 0x7b,
	}

	conn.Write(msg)

	fmt.Println("dispatcher connected")

	buf := make([]byte, 1024)

	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println("dispatcher read error:", err)
		return
	}

	fmt.Printf("dispatcher received %d bytes:\n%x\n", n, buf[:n])

	decodeTicket(buf[:n])
}

func sendPlate(conn net.Conn, plate string, timestamp uint32) {
	msg := make([]byte, 0)

	msg = append(msg, 0x20)
	msg = append(msg, byte(len(plate)))
	msg = append(msg, []byte(plate)...)

	ts := make([]byte, 4)
	binary.BigEndian.PutUint32(ts, timestamp)

	msg = append(msg, ts...)

	conn.Write(msg)

	fmt.Printf("sent plate=%s timestamp=%d\n", plate, timestamp)
}

func decodeTicket(data []byte) {
	if len(data) < 22 {
		fmt.Println("invalid ticket")
		return
	}

	if data[0] != 0x21 {
		fmt.Println("not a ticket")
		return
	}

	plateLen := int(data[1])
	plate := string(data[2 : 2+plateLen])

	offset := 2 + plateLen

	road := binary.BigEndian.Uint16(data[offset : offset+2])
	offset += 2

	mile1 := binary.BigEndian.Uint16(data[offset : offset+2])
	offset += 2

	ts1 := binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4

	mile2 := binary.BigEndian.Uint16(data[offset : offset+2])
	offset += 2

	ts2 := binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4

	speed := binary.BigEndian.Uint16(data[offset : offset+2])

	fmt.Println("Decoded Ticket:")
	fmt.Printf("plate=%s\n", plate)
	fmt.Printf("road=%d\n", road)
	fmt.Printf("mile1=%d\n", mile1)
	fmt.Printf("timestamp1=%d\n", ts1)
	fmt.Printf("mile2=%d\n", mile2)
	fmt.Printf("timestamp2=%d\n", ts2)
	fmt.Printf("speed=%d\n", speed)
}
