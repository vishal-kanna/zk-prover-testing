package circuit

import (
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/std/hash/sha2"
	"github.com/consensys/gnark/std/math/uints"
)

// InclusionCircuit defines the ZK circuit for Merkle inclusion proof
type InclusionCircuit struct {
	Root         [32]uints.U8        `gnark:",public"`
	Leaf         []uints.U8          // The transaction data
	Proof        [][]uints.U8        // The Merkle proof nodes (fixed depth)
	PathSelector []frontend.Variable // 0 if proof node is right, 1 if left
}

func NewInclusionCircuit(leafLen, proofDepth int) InclusionCircuit {
	proof := make([][]uints.U8, proofDepth)
	for i := range proof {
		proof[i] = make([]uints.U8, 32)
	}
	return InclusionCircuit{
		Leaf:         make([]uints.U8, leafLen),
		Proof:        proof,
		PathSelector: make([]frontend.Variable, proofDepth),
	}
}

// Define declares the circuit constraints
func (c *InclusionCircuit) Define(api frontend.API) error {
	uapi, err := uints.New[uints.U32](api)
	if err != nil {
		return err
	}

	// 1. Compute Transaction Hash: SHA256(Leaf)
	h, err := sha2.New(api)
	if err != nil {
		return err
	}
	h.Write(c.Leaf)
	txHash := h.Sum()

	// 2. Compute Leaf Hash: SHA256(0x00 || txHash)
	h, err = sha2.New(api)
	if err != nil {
		return err
	}
	h.Write([]uints.U8{uints.NewU8(0)}) // 0x00 prefix for leaf
	h.Write(txHash)
	currentHash := h.Sum()

	// 3. Iterate through proof
	for i := 0; i < len(c.Proof); i++ {
		h, err := sha2.New(api)
		if err != nil {
			return err
		}
		h.Write([]uints.U8{uints.NewU8(1)}) // 0x01 prefix for inner node

		// If PathSelector[i] == 0: InnerHash(currentHash, Proof[i])
		// If PathSelector[i] == 1: InnerHash(Proof[i], currentHash)

		// Select between currentHash and Proof[i]
		left := make([]uints.U8, 32)
		right := make([]uints.U8, 32)

		for j := 0; j < 32; j++ {
			left[j] = uints.U8{Val: api.Select(c.PathSelector[i], c.Proof[i][j].Val, currentHash[j].Val)}
			right[j] = uints.U8{Val: api.Select(c.PathSelector[i], currentHash[j].Val, c.Proof[i][j].Val)}
		}

		h.Write(left)
		h.Write(right)
		currentHash = h.Sum()
	}

	// 4. Verify against Root
	for i := 0; i < 32; i++ {
		uapi.ByteAssertEq(currentHash[i], c.Root[i])
	}

	return nil
}
