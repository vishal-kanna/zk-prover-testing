package circuit

import (
	"crypto/sha256"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/test"
)

func TestInclusionCircuit(t *testing.T) {
	assert := test.NewAssert(t)

	// Sample data
	leaf := []byte("hello")

	// Compute tx hash: SHA256(leaf)
	h := sha256.New()
	h.Write(leaf)
	txHash := h.Sum(nil)

	// Compute leaf hash: SHA256(0x00 || txHash)
	h = sha256.New()
	h.Write([]byte{0x00})
	h.Write(txHash)
	leafHash := h.Sum(nil)

	// Sample proof (1 level)
	sibling := []byte("world")
	h = sha256.New()
	h.Write(sibling)
	siblingHash := h.Sum(nil) // This is also a txHash in reality

	h = sha256.New()
	h.Write([]byte{0x00})
	h.Write(siblingHash)
	siblingLeafHash := h.Sum(nil)

	// Root: SHA256(0x01 || leafHash || siblingLeafHash)
	h = sha256.New()
	h.Write([]byte{0x01})
	h.Write(leafHash)
	h.Write(siblingLeafHash)
	root := h.Sum(nil)

	// Circuit
	circuit := NewInclusionCircuit(len(leaf), 1)

	// Witness
	witness := NewInclusionCircuit(len(leaf), 1)
	for i := 0; i < 32; i++ {
		witness.Root[i].Val = root[i]
	}
	for i := 0; i < len(leaf); i++ {
		witness.Leaf[i].Val = leaf[i]
	}
	for i := 0; i < 32; i++ {
		witness.Proof[0][i].Val = siblingLeafHash[i]
	}
	witness.PathSelector[0] = 0 // leaf is left, sibling is right

	err := test.IsSolved(&circuit, &witness, ecc.BN254.ScalarField())
	assert.NoError(err)
}
