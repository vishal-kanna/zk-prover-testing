package main

import (
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	sig := "Lock(uint256,address,uint256,address)"
	hash := crypto.Keccak256Hash([]byte(sig))
	fmt.Printf("Signature: %s\n", sig)
	fmt.Printf("Hash: %s\n", hash.Hex())
}
