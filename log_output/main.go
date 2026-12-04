package main

import (
	"log"
	"time"
	"uuid"
)

func main() {
	id := uuid.NewV4().String()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		log.Println(id)
	}
}
