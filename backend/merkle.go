package main

import (
	"crypto/sha256"
	"encoding/hex"
)

// MerkleTree represents a Merkle tree structure
type MerkleTree struct {
	Root *MerkleNode
}

// MerkleNode represents a node in the Merkle tree
type MerkleNode struct {
	Left  *MerkleNode
	Right *MerkleNode
	Data  string
}

// NewMerkleTree creates a new Merkle tree from a slice of transaction strings
func NewMerkleTree(transactions []string) *MerkleTree {
	if len(transactions) == 0 {
		return nil
	}

	var nodes []*MerkleNode

	// Create leaf nodes from transactions
	for _, tx := range transactions {
		hash := hashData(tx)
		nodes = append(nodes, &MerkleNode{
			Left:  nil,
			Right: nil,
			Data:  hash,
		})
	}

	// Build tree recursively
	for len(nodes) > 1 {
		var newLevel []*MerkleNode

		// Process pairs of nodes
		for i := 0; i < len(nodes); i += 2 {
			var left, right *MerkleNode
			left = nodes[i]

			// If odd number of nodes, duplicate the last one
			if i+1 < len(nodes) {
				right = nodes[i+1]
			} else {
				right = nodes[i] // Duplicate last node for odd count
			}

			// Create parent node by hashing the concatenation of left and right
			combined := left.Data + right.Data
			parentHash := hashData(combined)

			newLevel = append(newLevel, &MerkleNode{
				Left:  left,
				Right: right,
				Data:  parentHash,
			})
		}

		nodes = newLevel
	}

	return &MerkleTree{Root: nodes[0]}
}

// GetRootHash returns the root hash of the Merkle tree
func (mt *MerkleTree) GetRootHash() string {
	if mt == nil || mt.Root == nil {
		return ""
	}
	return mt.Root.Data
}

// hashData computes SHA-256 hash of input string and returns hex-encoded string
func hashData(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

