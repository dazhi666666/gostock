package main

import (
	"log"

	"go-stock/ai-assistant-web/server"
)

func main() {
	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}
