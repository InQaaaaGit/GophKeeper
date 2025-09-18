package main

import (
	"fmt"
	"gophkeeper/internal/server"
)

func main() {
	fmt.Println("GophKeeper Server starting...")
	server.Start()
}
