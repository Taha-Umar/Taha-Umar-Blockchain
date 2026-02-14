package main

import (
	"fmt"
	"os"
)

var Blockchain []Block

func main() {
	// Initialize blockchain with Genesis Block
	Blockchain = CreateBlockchain()

	if len(Blockchain) == 0 {
		fmt.Println("Failed to create blockchain")
		return
	}

	fmt.Println("=== Taha Umar Blockchain ===")
	fmt.Printf("Target block time: %v\n", TargetBlockTime)
	fmt.Printf("Initial difficulty: %d leading zeros (adjusts for ~5s mining)\n", CurrentDifficulty)
	fmt.Printf("Genesis Block initialized with transactions: %v\n", Blockchain[0].Transactions)

	// Get port from environment variable or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start the HTTP server
	StartServer(port)
}
