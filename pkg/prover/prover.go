package prover

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/cometbft/cometbft/crypto/merkle"
	"github.com/cometbft/cometbft/rpc/client/http"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/constraint"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	"github.com/vitwit/zk-state-transition/testing/circuit"
)

type ProofData struct {
	Root   [32]byte
	A      [2]string
	B      [2][2]string
	C      [2]string
	Inputs []string
}

type Prover struct {
	CompiledR1CS constraint.ConstraintSystem
	ProvingKey   groth16.ProvingKey
}

func NewProver() (*Prover, error) {
	fmt.Println("Initializing ZK Prover...")
	c := circuit.NewInclusionCircuit(circuit.MaxTxLen, circuit.MaxDepth)

	fmt.Println("Compiling circuit...")
	compiledR1CS, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &c)
	if err != nil {
		return nil, err
	}

	// Try to load keys from disk
	pkPath := "proving.key"
	var pk groth16.ProvingKey

	if _, err := os.Stat(pkPath); err == nil {
		fmt.Println("Loading proving key from disk...")
		pk = groth16.NewProvingKey(ecc.BN254)
		f, err := os.Open(pkPath)
		if err != nil {
			return nil, err
		}
		_, err = pk.ReadFrom(f)
		f.Close()
		if err != nil {
			return nil, err
		}
	} else {
		fmt.Println("Generating proving/verifying keys (this may take a few minutes)...")
		pk, _, err = groth16.Setup(compiledR1CS)
		if err != nil {
			return nil, err
		}

		fmt.Println("Saving proving key to disk...")
		f, err := os.Create(pkPath)
		if err != nil {
			fmt.Printf("Warning: failed to save proving key: %v\n", err)
		} else {
			_, err = pk.WriteTo(f)
			f.Close()
			if err != nil {
				fmt.Printf("Warning: failed to write proving key: %v\n", err)
			}
		}
	}

	fmt.Println("Prover initialized successfully.")
	return &Prover{
		CompiledR1CS: compiledR1CS,
		ProvingKey:   pk,
	}, nil
}

func (p *Prover) GenerateInclusionProof(rpcURL string, height int64, txHashStr string) (*ProofData, error) {
	client, err := http.New(rpcURL, "/websocket")
	if err != nil {
		return nil, err
	}

	block, err := client.Block(context.Background(), &height)
	if err != nil {
		return nil, err
	}

	var txIndex int
	var tx []byte

	targetHash, err := hex.DecodeString(txHashStr)
	if err != nil {
		return nil, err
	}

	found := false
	for i, t := range block.Block.Txs {
		h := sha256.Sum256(t)
		if bytes.Equal(h[:], targetHash) {
			txIndex = i
			tx = t
			found = true
			break
		}
	}

	if !found {
		// Try searching by Ethereum hash attribute
		query := fmt.Sprintf("ethereum_tx.ethereumTxHash='0x%s'", txHashStr)
		searchRes, err := client.TxSearch(context.Background(), query, false, nil, nil, "")
		if err == nil && len(searchRes.Txs) > 0 {
			for _, t := range searchRes.Txs {
				if t.Height == height {
					tx = t.Tx
					// Find the index in the block
					for i, blockTx := range block.Block.Txs {
						if bytes.Equal(blockTx, tx) {
							txIndex = i
							found = true
							break
						}
					}
					break
				}
			}
		}
	}

	if !found {
		return nil, fmt.Errorf("transaction with hash %s not found in block %d", txHashStr, height)
	}

	// Compute TxHash of the transaction
	txHash := sha256.Sum256(tx)

	txsHashes := make([][]byte, len(block.Block.Txs))
	for i, t := range block.Block.Txs {
		h := sha256.Sum256(t)
		txsHashes[i] = h[:]
	}

	root, proofs := merkle.ProofsFromByteSlices(txsHashes)
	proof := proofs[txIndex]

	if !bytes.Equal(root, block.Block.Header.DataHash) {
		return nil, fmt.Errorf("root mismatch! Computed: %x, Header: %x", root, block.Block.Header.DataHash)
	}

	// Pad proof to circuit.MaxDepth
	if len(proof.Aunts) > circuit.MaxDepth {
		return nil, fmt.Errorf("proof too deep: %d > %d", len(proof.Aunts), circuit.MaxDepth)
	}

	witness := circuit.NewInclusionCircuit(circuit.MaxTxLen, circuit.MaxDepth)
	for i := 0; i < 32; i++ {
		witness.Root[i].Val = root[i]
		witness.TxHash[i].Val = txHash[i]
	}

	currentIndex := int64(txIndex)
	for i := 0; i < len(proof.Aunts); i++ {
		for j := 0; j < 32; j++ {
			witness.Proof[i][j].Val = proof.Aunts[i][j]
		}
		witness.PathSelector[i] = currentIndex % 2
		witness.IsActive[i] = 1
		currentIndex /= 2
	}
	// Fill remaining proof levels with zeros (or identity)
	for i := len(proof.Aunts); i < circuit.MaxDepth; i++ {
		for j := 0; j < 32; j++ {
			witness.Proof[i][j].Val = 0
		}
		witness.PathSelector[i] = 0
		witness.IsActive[i] = 0
	}

	fullWitness, err := frontend.NewWitness(&witness, ecc.BN254.ScalarField())
	if err != nil {
		return nil, err
	}

	zkProof, err := groth16.Prove(p.CompiledR1CS, p.ProvingKey, fullWitness)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	zkProof.WriteRawTo(&buf)
	proofBytes := buf.Bytes()

	res := &ProofData{
		A: [2]string{
			"0x" + hex.EncodeToString(proofBytes[0:32]),
			"0x" + hex.EncodeToString(proofBytes[32:64]),
		},
		B: [2][2]string{
			{"0x" + hex.EncodeToString(proofBytes[64:96]), "0x" + hex.EncodeToString(proofBytes[96:128])},
			{"0x" + hex.EncodeToString(proofBytes[128:160]), "0x" + hex.EncodeToString(proofBytes[160:192])},
		},
		C: [2]string{
			"0x" + hex.EncodeToString(proofBytes[192:224]),
			"0x" + hex.EncodeToString(proofBytes[224:256]),
		},
	}
	copy(res.Root[:], root)

	for i := 0; i < 32; i++ {
		res.Inputs = append(res.Inputs, fmt.Sprintf("%d", root[i]))
	}
	for i := 0; i < 32; i++ {
		res.Inputs = append(res.Inputs, fmt.Sprintf("%d", txHash[i]))
	}

	return res, nil
}
