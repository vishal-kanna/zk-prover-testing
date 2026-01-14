package main

import (
	"fmt"
	"log"
	"os"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	"github.com/vitwit/zk-state-transition/testing/circuit"
)

func main() {
	// Use fixed sizes from the circuit package
	depth := circuit.MaxDepth
	leafLen := circuit.MaxTxLen

	fmt.Printf("Compiling circuit (depth=%d, leafLen=%d)...\n", depth, leafLen)
	c := circuit.NewInclusionCircuit(leafLen, depth)

	r1cs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &c)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Running setup...")
	_, vk, err := groth16.Setup(r1cs)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Exporting Solidity verifier...")
	f, err := os.Create("Verifier.sol")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	err = vk.ExportSolidity(f)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Verifier.sol exported successfully.")
}
