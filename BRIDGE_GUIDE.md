## Local Development Quickstart

Follow these steps to run the bridge using a local Evmos chain and a local Ethereum chain (Anvil/Hardhat).

### 1. Start your Chains
- **Evmos**: Ensure your local Evmos node is running (usually `http://localhost:26657` for CometBFT and `http://localhost:8545` for EVM).
- **Ethereum**: Start a local Ethereum node (e.g., `anvil` or `npx hardhat node`).

### 2. Generate and Deploy Verifier
```bash
# 1. Generate Verifier.sol
go run ./cmd/export_verifier/main.go

# 2. Deploy Verifier.sol to your local Ethereum node
# (Use Remix, Forge, or Hardhat to deploy)
```

### 3. Deploy Ethereum Bridge
To deploy the bridge, you need an initial root from Evmos.
```bash
# 1. Get a recent DataHash from Evmos
INITIAL_ROOT=$(curl -s http://localhost:26657/block | jq -r '.result.block.header.data_hash')
echo "Initial Root: 0x$INITIAL_ROOT"

# 2. Deploy contracts/EthereumBridge.sol
# Constructor Args: (Verifier_Address, 0x$INITIAL_ROOT)
```

### 4. Deploy Cosmos Lock
```bash
# Deploy contracts/CosmosLock.sol to your local Evmos EVM
```

### 5. Run the Relayer
```bash
# Build
go build -o relayer ./cmd/relayer/main.go

# Run (Replace addresses and private key)
./relayer \
  http://localhost:8545 \
  http://localhost:26657 \
  http://localhost:8546 \
  <LOCK_ADDR> \
  <BRIDGE_ADDR> \
  <PRIVATE_KEY>
```
*(Note: 8545 is Evmos EVM, 26657 is Evmos CometBFT, 8546 is local Ethereum)*

### 6. Test the Bridge
1.  **Lock**: Call `lock(eth_dest_addr)` on the `CosmosLock` contract on Evmos.
2.  **Watch**: The relayer will detect the event, generate a ZK proof, and submit it to Ethereum.
3.  **Verify**: Check the `Mint` event on the `EthereumBridge` contract on Ethereum.
