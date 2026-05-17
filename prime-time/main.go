package main

import (
	"bufio"
	"encoding/json"
	"log"
	"math"
	"net"
	"strings"
)

type Request struct {
	Method string   `json:"method"`
	Number *float64 `json:"number"`
}

type Response struct {
	Method string `json:"method"`
	Prime  bool   `json:"prime"`
}

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go handleConnection(conn)
	}
}

func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}

	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func handleConnection(c net.Conn) {
	reader := bufio.NewReader(c)
	defer c.Close()
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		var req Request
		err = json.Unmarshal([]byte(line), &req)

		if err != nil || req.Method != "isPrime" || req.Number == nil {
			c.Write([]byte("Incorrect request\n"))
			return
		}
		n := *req.Number
		isValid := (n == math.Trunc(n) && (isPrime(int(n))))
		res := Response{
			Method: "isPrime",
			Prime:  isValid,
		}
		b, err := json.Marshal(res)
		if err != nil {
			log.Println("Error during marshalling")
			return
		}
		_, writeErr := c.Write(append(b, '\n'))
		if writeErr != nil {
			log.Println("Eror during writing")
			return
		}
	}
}
