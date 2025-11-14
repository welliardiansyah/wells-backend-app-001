package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Worker started (minimal template). Press Ctrl+C to exit.")

	for {
		fmt.Println("Worker heartbeat:", time.Now().Format(time.RFC3339))
		time.Sleep(30 * time.Second)
	}
}
