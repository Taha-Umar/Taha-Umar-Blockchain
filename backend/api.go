package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// MineRequest represents the request body for mining a block
type MineRequest struct {
	Data string `json:"data"`
}

// MineResponse represents the response after mining a block
type MineResponse struct {
	Message string `json:"message"`
	Block   Block  `json:"block"`
}

// SearchResponse represents the response for search results
type SearchResponse struct {
	Found   bool     `json:"found"`
	Results []string `json:"results"`
}

// mineMux protects mining and difficulty adjustment from concurrent requests
var mineMux sync.Mutex

// enableCORS adds CORS headers to the response
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// handleBlocks returns the full blockchain as JSON
func handleBlocks(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Blockchain)
}

// handleMine accepts a JSON payload with "data" field and mines a new block
func handleMine(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Data == "" {
		http.Error(w, "Data field is required", http.StatusBadRequest)
		return
	}

	// Get the last block in the chain
	if len(Blockchain) == 0 {
		http.Error(w, "Blockchain not initialized", http.StatusInternalServerError)
		return
	}

	mineMux.Lock()
	defer mineMux.Unlock()

	prevBlock := Blockchain[len(Blockchain)-1]

	// Mine with current difficulty and time the operation
	start := time.Now()
	newBlock := MineBlock([]string{req.Data}, prevBlock, CurrentDifficulty)
	duration := time.Since(start)

	// Store mining duration in the block (for display)
	newBlock.MiningDurationMs = duration.Milliseconds()

	// Adjust difficulty to target ~5 seconds per block
	if duration < TargetBlockTime && CurrentDifficulty < MaxDifficulty {
		CurrentDifficulty++
	} else if duration > TargetBlockTime && CurrentDifficulty > MinDifficulty {
		CurrentDifficulty--
	}

	Blockchain = append(Blockchain, newBlock)

	// Return success response
	response := MineResponse{
		Message: fmt.Sprintf("Block mined successfully in %v (difficulty now %d)", duration.Round(time.Millisecond), CurrentDifficulty),
		Block:   newBlock,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// handleSearch searches all blocks for the given query parameter
func handleSearch(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	var results []string
	found := false

	// Search through all blocks
	for _, block := range Blockchain {
		// Search in transactions
		for _, tx := range block.Transactions {
			if strings.Contains(strings.ToLower(tx), strings.ToLower(query)) {
				found = true
				result := fmt.Sprintf("Block %d: %s", block.Index, tx)
				results = append(results, result)
			}
		}

		// Also search in hash, prevHash, merkleRoot (optional, but useful)
		if strings.Contains(strings.ToLower(block.Hash), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(block.PrevHash), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(block.MerkleRoot), strings.ToLower(query)) {
			found = true
			result := fmt.Sprintf("Block %d: Found in hash/metadata", block.Index)
			results = append(results, result)
		}
	}

	response := SearchResponse{
		Found:   found,
		Results: results,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// StartServer starts the HTTP server on the specified port
func StartServer(port string) {
	http.HandleFunc("/blocks", handleBlocks)
	http.HandleFunc("/mine", handleMine)
	http.HandleFunc("/search", handleSearch)

	fmt.Printf("🚀 Taha Umar Blockchain API Server starting on http://localhost:%s\n", port)
	fmt.Println("Endpoints:")
	fmt.Printf("  GET  http://localhost:%s/blocks  - Get full blockchain\n", port)
	fmt.Printf("  POST http://localhost:%s/mine    - Mine a new block\n", port)
	fmt.Printf("  GET  http://localhost:%s/search?q=<query>  - Search blockchain\n", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}
