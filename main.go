package main

import (
	"fmt"

	"assignment01bca/assignment01bca"
)

func main() {

	rollNumber := "22I-1635"

	bc := assignment01bca.NewBlockchain(rollNumber)

	bc.AddBlock("Alice to Bob - 635", 5)
	bc.AddBlock("Bob to Charlie", 8)
	bc.AddBlock("Charlie to Dave", 3)

	bc.ListBlocks()

	fmt.Println("\nVerifying Blockchain...")
	fmt.Println("Blockchain Valid:", bc.VerifyChain())

	fmt.Println("\nTampering Block 1...")
	bc.ChangeBlock(1, "Hacked Transaction")

	bc.ListBlocks()

	fmt.Println("\nVerifying Blockchain After Tampering...")
	fmt.Println("Blockchain Valid:", bc.VerifyChain())
}

