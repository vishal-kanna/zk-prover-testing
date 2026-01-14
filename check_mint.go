package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const EthereumBridgeABI = `[
	{
		"inputs": [
			{
				"internalType": "bytes32",
				"name": "",
				"type": "bytes32"
			}
		],
		"name": "processedTxs",
		"outputs": [
			{
				"internalType": "bool",
				"name": "",
				"type": "bool"
			}
		],
		"stateMutability": "view",
		"type": "function"
	}
]`

func main() {
	// Configuration
	ethRPC := "http://localhost:9545"
	bridgeAddr := common.HexToAddress("0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512")
	cosmosTxHashHex := "0xc88962a0d9dc7c56331e39eaded145eace68d13a19a8260f07d468e91b198821"

	client, err := ethclient.Dial(ethRPC)
	if err != nil {
		log.Fatal(err)
	}

	bridgeAbi, _ := abi.JSON(strings.NewReader(EthereumBridgeABI))

	// Convert Cosmos Tx Hash to bytes32
	var txHash [32]byte
	copy(txHash[:], common.FromHex(cosmosTxHashHex))

	data, err := bridgeAbi.Pack("processedTxs", txHash)
	if err != nil {
		log.Fatal(err)
	}

	msg := ethereum.CallMsg{
		To:   &bridgeAddr,
		Data: data,
	}

	res, err := client.CallContract(context.Background(), msg, nil)
	if err != nil {
		log.Fatal(err)
	}

	var processed bool
	err = bridgeAbi.UnpackIntoInterface(&processed, "processedTxs", res)
	if err != nil {
		log.Fatal(err)
	}

	if processed {
		fmt.Printf("✅ Success: Transaction %s has been processed and minted!\n", cosmosTxHashHex)
	} else {
		fmt.Printf("❌ Pending: Transaction %s has NOT been processed yet.\n", cosmosTxHashHex)
	}
}
