package main

import (
	"fmt"
	"log"
	"net"
)

var Insert = int('=')

func main() {

	adress, _ := net.ResolveUDPAddr("udp", ":8080")
	conn, err := net.ListenUDP("udp", adress)
	store := make(map[string]string, 0)
	store["version"] = "Ken's Ken's Key-Value Store 1.0"
	if err != nil {
		log.Fatal("Listen failed", err)
	}

	for {
		buffer := make([]byte, 1000)
		isInsertReq := false
		n, addr, err := conn.ReadFromUDP(buffer)
		for i, b := range buffer[:n] {
			if int(b) == Insert {
				key := string(buffer[:i])
				if key == "version" {
					break
				}
				value := string(buffer[i+1 : n])
				store[key] = value
				isInsertReq = true
				break
			}
		}

		if !isInsertReq {
			key := string(buffer[:n])
			value, ok := store[key]
			if !ok {
				return
			}
			res := fmt.Sprintf("%s=%s", key, value)
			_, err = conn.WriteToUDP([]byte(res), addr)
			if err != nil {
				return
			}
		}

		if err != nil {
			log.Fatal(err)
		}

	}

}
