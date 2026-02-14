package main

import (
	"fmt"
	"strings"
	"time"
)

// Target block time for difficulty adjustment
const (
	TargetBlockTime = 5 * time.Second
	MinDifficulty   = 1
	MaxDifficulty   = 6
)

// CurrentDifficulty is adjusted dynamically so mining takes ~TargetBlockTime per block
var CurrentDifficulty = 2

// Block represents a single block in the Taha Umar Blockchain.
type Block struct {
	Index           int
	Timestamp       string
	Transactions    []string
	PrevHash        string
	Hash            string
	Nonce           int
	MerkleRoot      string
	DifficultyUsed  int   `json:"DifficultyUsed"`  // leading zeros required when this block was mined
	MiningDurationMs int64 `json:"MiningDurationMs"` // time taken to mine this block in milliseconds (0 for Genesis)
}

// CalculateHash computes the SHA-256 hash of the block's contents.
func (b *Block) CalculateHash() string {
	txData := strings.Join(b.Transactions, ",")
	data := fmt.Sprintf("%d%s%s%s%d%s%d",
		b.Index,
		b.Timestamp,
		txData,
		b.PrevHash,
		b.Nonce,
		b.MerkleRoot,
		b.DifficultyUsed,
	)
	// Reuse the hashData helper from merkle.go
	return hashData(data)
}

// CreateBlockchain initializes the chain with the Genesis Block.
func CreateBlockchain() []Block {
	// Genesis Block MUST have exactly ["22l-6706"] as transactions.
	genesisTransactions := []string{"22l-6706"}

	merkleTree := NewMerkleTree(genesisTransactions)
	merkleRoot := ""
	if merkleTree != nil {
		merkleRoot = merkleTree.GetRootHash()
	}

	genesisBlock := Block{
		Index:          0,
		Timestamp:      time.Now().UTC().Format(time.RFC3339),
		Transactions:   genesisTransactions,
		PrevHash:       "0",
		Nonce:          0,
		MerkleRoot:     merkleRoot,
		DifficultyUsed: 0, // Genesis has no PoW requirement
	}

	// Compute the block hash after all fields are set.
	genesisBlock.Hash = genesisBlock.CalculateHash()

	return []Block{genesisBlock}
}

// MineBlock mines a new block with the given transactions using Proof of Work.
// difficulty is the number of leading zeros required in the block hash.
func MineBlock(transactions []string, prevBlock Block, difficulty int) Block {
	// Calculate Merkle Root for transactions
	merkleTree := NewMerkleTree(transactions)
	merkleRoot := ""
	if merkleTree != nil {
		merkleRoot = merkleTree.GetRootHash()
	}

	// Create new block
	newBlock := Block{
		Index:          prevBlock.Index + 1,
		Timestamp:      time.Now().UTC().Format(time.RFC3339),
		Transactions:   transactions,
		PrevHash:       prevBlock.Hash,
		Nonce:          0,
		MerkleRoot:     merkleRoot,
		DifficultyUsed: difficulty,
	}

	// Proof of Work: Find nonce that makes hash start with difficulty zeros
	targetPrefix := strings.Repeat("0", difficulty)
	for {
		newBlock.Hash = newBlock.CalculateHash()
		if strings.HasPrefix(newBlock.Hash, targetPrefix) {
			break
		}
		newBlock.Nonce++
	}

	return newBlock
}

// IsValid checks the integrity of the blockchain.
// It verifies that each block's hash is correct and that PrevHash links are valid.
func IsValid(chain []Block) bool {
	if len(chain) == 0 {
		return false
	}

	// Check Genesis Block (no PoW requirement)
	genesis := chain[0]
	if genesis.Index != 0 || genesis.PrevHash != "0" {
		return false
	}
	if genesis.Hash != genesis.CalculateHash() {
		return false
	}

	// Check subsequent blocks
	for i := 1; i < len(chain); i++ {
		current := chain[i]
		prev := chain[i-1]

		// Verify index sequence
		if current.Index != prev.Index+1 {
			return false
		}

		// Verify previous hash link
		if current.PrevHash != prev.Hash {
			return false
		}

		// Verify current block hash
		if current.Hash != current.CalculateHash() {
			return false
		}

		// Verify hash meets difficulty used when this block was mined
		targetPrefix := strings.Repeat("0", current.DifficultyUsed)
		if !strings.HasPrefix(current.Hash, targetPrefix) {
			return false
		}
	}

	return true
}
