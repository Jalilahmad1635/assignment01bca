package main

import (
	"fmt"

	"assignment01bca/assignment01bca"
)

func main() {

	rollNumber := "22I-1635"

	// Initialize blockchain
	bc := assignment01bca.NewBlockchain(rollNumber)

	// Last 3 digits injection example: 234
	bc.AddBlock("Alice to Bob - 635", 5)
	bc.AddBlock("Bob to Charlie", 8)
	bc.AddBlock("Charlie to Dave", 3)

	// Print blockchain
	bc.ListBlocks()

	// Verify blockchain
	fmt.Println("\nVerifying Blockchain...")
	fmt.Println("Blockchain Valid:", bc.VerifyChain())

	// Tamper with Block 1
	fmt.Println("\nTampering Block 1...")
	bc.ChangeBlock(1, "Hacked Transaction")

	// Print again
	bc.ListBlocks()

	// Verify again
	fmt.Println("\nVerifying Blockchain After Tampering...")
	fmt.Println("Blockchain Valid:", bc.VerifyChain())
}
