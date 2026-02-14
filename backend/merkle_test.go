package main

import (
	"testing"
)

func TestMerkleTree_SingleTransaction(t *testing.T) {
	transactions := []string{"22l-6706"}
	tree := NewMerkleTree(transactions)

	if tree == nil {
		t.Fatal("MerkleTree should not be nil")
	}

	rootHash := tree.GetRootHash()
	if rootHash == "" {
		t.Fatal("Root hash should not be empty")
	}

	// Root hash should be 64 characters (SHA-256 hex encoded)
	if len(rootHash) != 64 {
		t.Errorf("Expected root hash length 64, got %d", len(rootHash))
	}

	t.Logf("Single transaction root hash: %s", rootHash)
}

func TestMerkleTree_MultipleTransactions(t *testing.T) {
	transactions := []string{
		"Transaction 1",
		"Transaction 2",
		"Transaction 3",
		"Transaction 4",
	}
	tree := NewMerkleTree(transactions)

	if tree == nil {
		t.Fatal("MerkleTree should not be nil")
	}

	rootHash := tree.GetRootHash()
	if rootHash == "" {
		t.Fatal("Root hash should not be empty")
	}

	if len(rootHash) != 64 {
		t.Errorf("Expected root hash length 64, got %d", len(rootHash))
	}

	t.Logf("Multiple transactions root hash: %s", rootHash)
}

func TestMerkleTree_OddNumberOfTransactions(t *testing.T) {
	transactions := []string{
		"Tx1",
		"Tx2",
		"Tx3",
	}
	tree := NewMerkleTree(transactions)

	if tree == nil {
		t.Fatal("MerkleTree should not be nil")
	}

	rootHash := tree.GetRootHash()
	if rootHash == "" {
		t.Fatal("Root hash should not be empty")
	}

	if len(rootHash) != 64 {
		t.Errorf("Expected root hash length 64, got %d", len(rootHash))
	}

	t.Logf("Odd number of transactions root hash: %s", rootHash)
}

func TestMerkleTree_Deterministic(t *testing.T) {
	transactions := []string{"22l-6706", "test-tx-2"}

	tree1 := NewMerkleTree(transactions)
	tree2 := NewMerkleTree(transactions)

	hash1 := tree1.GetRootHash()
	hash2 := tree2.GetRootHash()

	if hash1 != hash2 {
		t.Errorf("Merkle tree should be deterministic. Hash1: %s, Hash2: %s", hash1, hash2)
	}
}

func TestMerkleTree_EmptyTransactions(t *testing.T) {
	transactions := []string{}
	tree := NewMerkleTree(transactions)

	if tree != nil {
		t.Error("MerkleTree should be nil for empty transactions")
	}
}

