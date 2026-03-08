package assignment01bca

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"time"
)

type block struct {
	Transaction  string
	Nonce        int
	PreviousHash string
	CurrentHash  string
	Index        int
	Timestamp    string
}

var blockchain []*block

func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return fmt.Sprintf("%x", hash)
}

func NewBlock(transaction string, nonce int, previousHash string) *block {
	index := len(blockchain)
	timestamp := time.Now().String()
	data := transaction + strconv.Itoa(nonce) + previousHash + strconv.Itoa(index) + timestamp
	b := &block{
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
		CurrentHash:  CalculateHash(data),
		Index:        index,
		Timestamp:    timestamp,
	}
	blockchain = append(blockchain, b)
	return b
}

func ListBlocks() {
	for _, b := range blockchain {
		fmt.Println("--------------------------------------------------")
		fmt.Printf("Index       : %d\n", b.Index)
		fmt.Printf("Transaction : %s\n", b.Transaction)
		fmt.Printf("Nonce       : %d\n", b.Nonce)
		fmt.Printf("Timestamp   : %s\n", b.Timestamp)
		fmt.Printf("Prev Hash   : %s\n", b.PreviousHash)
		fmt.Printf("Curr Hash   : %s\n", b.CurrentHash)
	}
	fmt.Println("--------------------------------------------------")
}

func ChangeBlock(index int, newTransaction string) {
	if index < 0 || index >= len(blockchain) {
		fmt.Println("Invalid block index")
		return
	}
	blockchain[index].Transaction = newTransaction
	fmt.Printf("Block %d transaction changed to: %s\n", index, newTransaction)
}

func VerifyChain() {
	fmt.Println("\n--- Verifying Blockchain ---")
	valid := true
	for i := 1; i < len(blockchain); i++ {
		curr := blockchain[i]
		prev := blockchain[i-1]

		// Recompute expected hash of previous block
		data := prev.Transaction + strconv.Itoa(prev.Nonce) + prev.PreviousHash + strconv.Itoa(prev.Index) + prev.Timestamp
		expectedHash := CalculateHash(data)

		if curr.PreviousHash != expectedHash {
			fmt.Printf("Block %d is INVALID - previous hash mismatch! :( \n", i)
			valid = false
		} else if curr.PreviousHash != prev.CurrentHash {
			fmt.Printf("Block %d is INVALID - hash link broken! :( \n", i)
			valid = false
		}
	}
	if valid {
		fmt.Println("Blockchain is VALID :) ")
	}
}
