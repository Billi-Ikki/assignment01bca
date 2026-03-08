package main

import (
	"assignment01bca_i221636/assignment01bca"
	"fmt"
)

func main() {

	b0 := assignment01bca.NewBlock("Genesis Block - 22I-1636", 20, "0") // genesis block with roll number 1636 , (Nonce : 20 (sum of digits in roll number) , PreviousHash : "0" (for genesis block))

	b1 := assignment01bca.NewBlock("Bilal to Humayun - 636", 10, b0.CurrentHash)

	b2 := assignment01bca.NewBlock("Hummayun to Saif - 50 coins", 7, b1.CurrentHash)

	assignment01bca.NewBlock("Saif to Umer - 20 coins", 3, b2.CurrentHash)

	fmt.Println("=== List of All Blocks ===")
	assignment01bca.ListBlocks()

	fmt.Println("\n=== Verifying Chain (before tamper) ===")
	assignment01bca.VerifyChain()

	fmt.Println("\n=== Tampering with Block 1 ===")
	assignment01bca.ChangeBlock(1, "HACKED TRANSACTION")

	fmt.Println("\n=== Verifying Chain (after tamper) ===")
	assignment01bca.VerifyChain()
}
