package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/cometbft/cometbft/crypto/merkle"
	"github.com/cometbft/cometbft/rpc/client/http"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	"github.com/vitwit/zk-state-transition/testing/circuit"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: prover <rpc_url> <height> <tx_index_or_hash>")
		return
	}

	rpcURL := os.Args[1]
	height, _ := strconv.ParseInt(os.Args[2], 10, 64)
	txArg := os.Args[3]

	client, err := http.New(rpcURL, "/websocket")
	if err != nil {
		log.Fatal(err)
	}

	// 1. Fetch Block
	block, err := client.Block(context.Background(), &height)
	if err != nil {
		log.Fatal(err)
	}

	var txIndex int
	var tx []byte
	var txHash []byte

	// Try to parse txArg as index first
	if idx, err := strconv.Atoi(txArg); err == nil {
		if idx >= len(block.Block.Txs) {
			log.Fatalf("Transaction index %d out of bounds (total %d)", idx, len(block.Block.Txs))
		}
		txIndex = idx
		tx = block.Block.Txs[txIndex]
		h := sha256.Sum256(tx)
		txHash = h[:]
	} else {
		// Try to parse as hash
		targetHash, err := hex.DecodeString(txArg)
		if err != nil {
			log.Fatalf("Invalid transaction index or hash: %v", err)
		}

		found := false
		for i, t := range block.Block.Txs {
			h := sha256.Sum256(t)
			if string(h[:]) == string(targetHash) {
				txIndex = i
				tx = t
				txHash = h[:]
				found = true
				break
			}
		}

		if !found {
			log.Fatalf("Transaction with hash %s not found in block %d", txArg, height)
		}
	}

	fmt.Printf("Found transaction at index %d: %s\n", txIndex, hex.EncodeToString(txHash))

	// 2. Get Merkle Proof
	fmt.Println("Reconstructing Merkle proof...")

	// Convert txs to hashes for merkle tree
	// In CometBFT, the leaves of the Merkle tree are the SHA256 hashes of the transactions
	txsHashes := make([][]byte, len(block.Block.Txs))
	for i, t := range block.Block.Txs {
		h := sha256.Sum256(t)
		txsHashes[i] = h[:]
	}

	// Build the tree and get proof for txIndex
	root, proofs := merkle.ProofsFromByteSlices(txsHashes)
	proof := proofs[txIndex]

	// Verify the root matches block header
	if hex.EncodeToString(root) != hex.EncodeToString(block.Block.Header.DataHash) {
		log.Fatalf("Root mismatch! Computed: %x, Header: %x", root, block.Block.Header.DataHash)
	}

	// 3. Setup Circuit
	fmt.Println("Compiling circuit...")
	depth := len(proof.Aunts)

	c := circuit.NewInclusionCircuit(len(tx), depth)
	r1cs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &c)
	if err != nil {
		log.Fatal(err)
	}

	pk, vk, err := groth16.Setup(r1cs)
	if err != nil {
		log.Fatal(err)
	}

	// 4. Create Witness
	witness := circuit.NewInclusionCircuit(len(tx), depth)
	for i := 0; i < 32; i++ {
		witness.Root[i].Val = root[i]
	}
	for i := 0; i < len(tx); i++ {
		witness.Leaf[i].Val = tx[i]
	}

	// Fill proof aunts and path selectors
	currentIndex := int64(txIndex)
	for i := 0; i < depth; i++ {
		for j := 0; j < 32; j++ {
			witness.Proof[i][j].Val = proof.Aunts[i][j]
		}
		witness.PathSelector[i] = currentIndex % 2
		currentIndex /= 2
	}

	fullWitness, err := frontend.NewWitness(&witness, ecc.BN254.ScalarField())
	if err != nil {
		log.Fatal(err)
	}

	publicWitness, err := fullWitness.Public()
	if err != nil {
		log.Fatal(err)
	}

	// 5. Generate Proof
	fmt.Println("Generating ZK proof...")
	zkProof, err := groth16.Prove(r1cs, pk, fullWitness)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("zkProof---------", zkProof)

	// 6. Verify Proof
	fmt.Println("Verifying ZK proof...")
	err = groth16.Verify(zkProof, vk, publicWitness)
	if err != nil {
		log.Fatal("Verification failed!")
	}

	fmt.Println("Success! ZK proof verified.")
}
