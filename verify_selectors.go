package main

import (
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	sigs := []string{
		"currentLockId()",
		"lock(address)",
	}
	for _, sig := range sigs {
		hash := crypto.Keccak256Hash([]byte(sig))
		fmt.Printf("Signature: %s, Selector: %s\n", sig, hash.Hex()[:10])
	}
}
