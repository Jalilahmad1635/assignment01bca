package assignment01bca

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

type Block struct {
	Index        int
	Timestamp    string
	Transaction  string
	Nonce        int
	PreviousHash string
	Hash         string
}

// CalculateHash calculates SHA-256 hash of the given string
func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(hash[:])
}

// NewBlock creates a new block
func NewBlock(transaction string, nonce int, previousHash string, index int) *Block {
	block := &Block{
		Index:        index,
		Timestamp:    time.Now().Format(time.RFC3339),
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
	}

	data := block.Transaction +
		strconv.Itoa(block.Nonce) +
		block.PreviousHash +
		strconv.Itoa(block.Index) +
		block.Timestamp

	block.Hash = CalculateHash(data)

	return block
}
