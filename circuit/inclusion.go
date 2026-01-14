package circuit

import (
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/std/hash/sha2"
	"github.com/consensys/gnark/std/math/uints"
)

const (
	MaxTxLen = 512 // Fixed max transaction length
	MaxDepth = 20  // Fixed max Merkle tree depth
)

// InclusionCircuit defines the ZK circuit for Merkle inclusion proof with fixed sizes
type InclusionCircuit struct {
	Root         [32]uints.U8        `gnark:",public"`
	TxHash       [32]uints.U8        `gnark:",public"`
	Proof        [][]uints.U8        // The Merkle proof nodes (fixed depth)
	PathSelector []frontend.Variable // 0 if proof node is right, 1 if left
	IsActive     []frontend.Variable // 1 if this level is part of the proof, 0 if padding
}

func NewInclusionCircuit(leafLen, proofDepth int) InclusionCircuit {
	proof := make([][]uints.U8, proofDepth)
	for i := range proof {
		proof[i] = make([]uints.U8, 32)
	}
	return InclusionCircuit{
		Proof:        proof,
		PathSelector: make([]frontend.Variable, proofDepth),
		IsActive:     make([]frontend.Variable, proofDepth),
	}
}

// Define declares the circuit constraints
func (c *InclusionCircuit) Define(api frontend.API) error {
	// 1. Compute Leaf Hash: SHA256(0x00 || TxHash)
	h, err := sha2.New(api)
	if err != nil {
		return err
	}
	h.Write([]uints.U8{uints.NewU8(0)}) // 0x00 prefix for leaf
	h.Write(c.TxHash[:])
	currentHash := h.Sum()

	// 2. Iterate through proof
	for i := 0; i < len(c.Proof); i++ {
		h, err := sha2.New(api)
		if err != nil {
			return err
		}
		h.Write([]uints.U8{uints.NewU8(1)}) // 0x01 prefix for inner node

		// Select between currentHash and Proof[i]
		left := make([]uints.U8, 32)
		right := make([]uints.U8, 32)

		for j := 0; j < 32; j++ {
			left[j] = uints.U8{Val: api.Select(c.PathSelector[i], c.Proof[i][j].Val, currentHash[j].Val)}
			right[j] = uints.U8{Val: api.Select(c.PathSelector[i], currentHash[j].Val, c.Proof[i][j].Val)}
		}

		h.Write(left)
		h.Write(right)
		nextHash := h.Sum()

		// If IsActive[i] == 1, currentHash = nextHash
		// If IsActive[i] == 0, currentHash = currentHash
		for j := 0; j < 32; j++ {
			currentHash[j].Val = api.Select(c.IsActive[i], nextHash[j].Val, currentHash[j].Val)
		}
	}

	// 3. Verify against Root
	uapi, err := uints.New[uints.U32](api)
	if err != nil {
		return err
	}
	for i := 0; i < 32; i++ {
		uapi.ByteAssertEq(currentHash[i], c.Root[i])
	}

	return nil
}
