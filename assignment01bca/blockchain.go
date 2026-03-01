package assignment01bca

import (
	"fmt"
	"strconv"
)

type Blockchain struct {
	Blocks []*Block
}

// NewBlockchain initializes blockchain with personalized Genesis block
func NewBlockchain(rollNumber string) *Blockchain {

	// Calculate sum of digits of roll number
	sum := 0
	for _, ch := range rollNumber {
		if ch >= '0' && ch <= '9' {
			sum += int(ch - '0')
		}
	}

	genesis := NewBlock(
		"Genesis Block - "+rollNumber,
		sum,
		"0",
		0,
	)

	return &Blockchain{
		Blocks: []*Block{genesis},
	}
}

// AddBlock adds a new block to blockchain
func (bc *Blockchain) AddBlock(transaction string, nonce int) {
	prevBlock := bc.Blocks[len(bc.Blocks)-1]
	newBlock := NewBlock(
		transaction,
		nonce,
		prevBlock.Hash,
		len(bc.Blocks),
	)

	bc.Blocks = append(bc.Blocks, newBlock)
}

// ListBlocks prints all blocks neatly
func (bc *Blockchain) ListBlocks() {
	fmt.Println("=========== BLOCKCHAIN ===========")
	for _, block := range bc.Blocks {
		fmt.Println("----------------------------------")
		fmt.Println("Index:", block.Index)
		fmt.Println("Timestamp:", block.Timestamp)
		fmt.Println("Transaction:", block.Transaction)
		fmt.Println("Nonce:", block.Nonce)
		fmt.Println("Previous Hash:", block.PreviousHash)
		fmt.Println("Current Hash :", block.Hash)
		fmt.Println("----------------------------------")
	}
}

// ChangeBlock modifies transaction of given block and recalculates its hash
func (bc *Blockchain) ChangeBlock(index int, newTransaction string) {
	if index <= 0 || index >= len(bc.Blocks) {
		fmt.Println("Invalid block index. Cannot tamper Genesis block.")
		return
	}

	block := bc.Blocks[index]
	block.Transaction = newTransaction

	data := block.Transaction +
		strconv.Itoa(block.Nonce) +
		block.PreviousHash +
		strconv.Itoa(block.Index) +
		block.Timestamp

	block.Hash = CalculateHash(data)
}

// VerifyChain checks blockchain integrity
func (bc *Blockchain) VerifyChain() bool {

	for i := 1; i < len(bc.Blocks); i++ {

		current := bc.Blocks[i]
		previous := bc.Blocks[i-1]

		// Recalculate current hash
		data := current.Transaction +
			strconv.Itoa(current.Nonce) +
			current.PreviousHash +
			strconv.Itoa(current.Index) +
			current.Timestamp

		recalculatedHash := CalculateHash(data)

		// Check hash integrity
		if current.Hash != recalculatedHash {
			return false
		}

		// Check chain linking
		if current.PreviousHash != previous.Hash {
			return false
		}
	}

	return true
}
