package main

import (
	"bufio"
	"log"
	"net"
	"strings"
	"sync"
)

var BobAddress = "7YWHMfk9JZe0LM0g1ZauHuiSxhI"

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		log.Println(conn)
		if err != nil {
			return
		}
		go handleConnection(conn)
	}
}

func rewriteAddresses(msg string) string {
	parts := strings.Split(msg, " ")
	for i, word := range parts {
		if len(word) >= 26 && len(word) <= 35 && word[0] == '7' {
			// Vérifier que le mot est bien alphanumérique
			allAlnum := true
			for _, c := range word {
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
					allAlnum = false
					break
				}
			}
			if allAlnum {
				parts[i] = BobAddress
			}
		}
	}
	return strings.Join(parts, " ")
}

func handleConnection(client net.Conn) {
	server, err := net.Dial("tcp", "chat.protohackers.com:16963")
	if err != nil {
		return
	}

	var once sync.Once
	closeAll := func() {
		client.Close()
		server.Close()
	}

	go func() {
		reader := bufio.NewReader(server)
		for {
			// ReadString retourne une erreur si pas de '\n' → EOF sans newline ignoré
			line, err := reader.ReadString('\n')
			if err != nil {
				break
			}
			msg := strings.TrimRight(line, "\n")
			msg = rewriteAddresses(msg)
			if _, err := client.Write([]byte(msg + "\n")); err != nil {
				break
			}
		}
		once.Do(closeAll)
	}()

	reader := bufio.NewReader(client)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break // Inclut le cas "déconnexion sans newline finale"
		}
		msg := strings.TrimRight(line, "\n")
		msg = rewriteAddresses(msg)
		if _, err := server.Write([]byte(msg + "\n")); err != nil {
			break
		}
	}
	once.Do(closeAll)
}
