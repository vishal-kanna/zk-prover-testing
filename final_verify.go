package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"

	"github.com/cometbft/cometbft/crypto/merkle"
)

func main() {
	// Transaction from your JSON
	txBase64 := "CpABCo0BChwvY29zbW9zLmJhbmsudjFiZXRhMS5Nc2dTZW5kEm0KLWNvc21vczEwZXllbmxlc2Q0bW51cXFqeDNyZ3dxMDR1ZW5wdmczNzh2dm1jchItY29zbW9zMWx4amt2bXFtZGhrYW51M3M5bTJlYWdoY3NkeTRubHBjcmU3bXdwGg0KBXN0YWtlEgQxMTExElgKUApGCh8vY29zbW9zLmNyeXB0by5zZWNwMjU2azEuUHViS2V5EiMKIQOdTJH1dlzH2m7E/AomOiWQvarLdbj03KnLRjlbn21SvxIECgIIARgCEgQQwJoMGkBX3c81mxBgfIdo42PWtKyGzXSIWvKyQYfGheQI49K1LRvKfr6KosVlosrO1mnR013KSNWMfTHjh+rIXdPWCGoz"
	txBytes, _ := base64.StdEncoding.DecodeString(txBase64)

	// Expected DataHash from your JSON header
	expectedDataHash := "4DF18DD22D3DE857194D20A8295D1C19D61F5C9655A7DDBD19BF52579B945CB5"

	// Step 1: Hash the transaction (CometBFT standard)
	txHash := sha256.Sum256(txBytes)
	fmt.Printf("Tx Hash: %X\n", txHash)

	// Step 2: Build Merkle Tree with the hash as the leaf
	// For 1 transaction, the root is SHA256(0x00 || txHash)
	computedRoot := merkle.HashFromByteSlices([][]byte{txHash[:]})
	fmt.Printf("Computed Root: %X\n", computedRoot)
	fmt.Printf("Expected Root: %s\n", expectedDataHash)

	if hex.EncodeToString(computedRoot) == "4df18dd22d3de857194d20a8295d1c19d61f5c9655a7ddbd19bf52579b945cb5" {
		fmt.Println("✅ The logic is 100% correct.")
	}
}
