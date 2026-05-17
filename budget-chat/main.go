package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"sync"
)

type users struct {
	mu   sync.Mutex
	list map[net.Conn]string
}

func main() {

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		return
	}
	defer ln.Close()
	users := users{list: make(map[net.Conn]string)}
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go handleConnection(conn, &users)
	}
}

func broadcast(c net.Conn, users *users, annonce string) error {
	buffer := []byte(annonce)
	users.mu.Lock()
	for user := range users.list {
		if user == c {
			continue
		}
		_, err := user.Write(buffer)
		if err != nil {
			return err
		}
	}
	users.mu.Unlock()

	return nil
}

func setupUsername(c net.Conn, users *users) error {
	_, err := c.Write([]byte("Welcome to budgetchat! What shall I call you?\n"))
	if err != nil {
		return err
	}
	reader := bufio.NewScanner(c)
	reader.Scan()
	name := reader.Text()
	if name == "" || !regexp.MustCompile(`^[a-zA-Z0-9]*$`).MatchString(name) {
		return errors.New("Invalid name")
	}
	users.mu.Lock()
	users.list[c] = name
	users.mu.Unlock()
	return err
}

func handleConnection(c net.Conn, users *users) {
	defer c.Close()
	err := setupUsername(c, users)
	if err != nil {
		c.Write([]byte("Invalid Name\n"))
		return
	}
	users.mu.Lock()
	username := users.list[c]
	users.mu.Unlock()
	broadcast(c, users, fmt.Sprintf("* %s has joined the room\n", username))
	presentUserslist := make([]string, 0)
	var presentsUsers string
	users.mu.Lock()
	for conn, user := range users.list {
		if conn == c {
			continue
		}
		presentUserslist = append(presentUserslist, user)
	}
	users.mu.Unlock()
	presentsUsers = strings.Join(presentUserslist, ",")
	presenceNotifcation := fmt.Sprintf("* The room contains %s\n", presentsUsers)
	c.Write([]byte(presenceNotifcation))

	scanner := bufio.NewScanner(c)
	for scanner.Scan() {
		message := scanner.Text()
		broadcast(c, users, fmt.Sprintf("[%s] %s\n", username, message))
	}
	broadcast(c, users, fmt.Sprintf("* %s has left the room\n", username))
	users.mu.Lock()
	delete(users.list, c)
	users.mu.Unlock()

}
