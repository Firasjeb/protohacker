package main

import (
	"log"
	"speeddaemon/internal"
)

func main() {

	s := internal.NewServer()
	err := s.Start()
	if err != nil {
		log.Fatal(err)
	}

}
