package main

import (
	"fmt"
	"time"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	"github.com/vitwit/zk-state-transition/testing/circuit"
)

func main() {
	start := time.Now()
	c := circuit.NewInclusionCircuit(circuit.MaxTxLen, circuit.MaxDepth)
	compiledR1CS, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &c)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Compile took: %v\n", time.Since(start))
	fmt.Printf("Constraints: %d\n", compiledR1CS.GetNbConstraints())

	start = time.Now()
	_, _, err = groth16.Setup(compiledR1CS)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Setup took: %v\n", time.Since(start))
}
