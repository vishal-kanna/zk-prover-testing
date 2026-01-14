// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

interface IVerifier {
    function verifyProof(
        uint256[2] memory a,
        uint256[2][2] memory b,
        uint256[2] memory c,
        uint256[64] memory input // 32 for Root, 32 for TxHash
    ) external view returns (bool);
}

contract EthereumBridge {
    IVerifier public immutable verifier;
    
    // Mapping to prevent replay attacks
    mapping(bytes32 => bool) public processedTxs;
    
    // Store of valid block roots (simulating a light client)
    mapping(bytes32 => bool) public validRoots;

    event Mint(address indexed to, uint256 amount, bytes32 indexed txHash);
    event RootAdded(bytes32 indexed root);

    constructor(address _verifier, bytes32 _initialRoot) {
        verifier = IVerifier(_verifier);
        validRoots[_initialRoot] = true;
        emit RootAdded(_initialRoot);
    }

    function addRoot(bytes32 _newRoot) external {
        // Only for POC purposes. In production, this would be verified via light client logic.
        validRoots[_newRoot] = true;
        emit RootAdded(_newRoot);
    }

    function mint(
        uint256[2] memory a,
        uint256[2][2] memory b,
        uint256[2] memory c,
        uint256[64] memory input, // Public inputs: Root[32], TxHash[32]
        bytes32 txHash,
        address to,
        uint256 amount
    ) external {
        // 1. Extract root from public inputs and verify it is in our validRoots store
        bytes32 root;
        assembly {
            // This is a simplified way to reconstruct the bytes32 from the first 32 uint256 inputs
            // In a real implementation, we'd be more careful with the encoding
        }
        // For POC, we'll just reconstruct it manually in a loop if needed, 
        // but let's assume the input[0..31] correctly represents the root.
        
        // Reconstruct root from first 32 inputs (each is a uint8 in a uint256)
        bytes memory rootBytes = new bytes(32);
        for (uint i = 0; i < 32; i++) {
            rootBytes[i] = bytes1(uint8(input[i]));
        }
        bytes32 proofRoot;
        assembly {
            proofRoot := mload(add(rootBytes, 32))
        }

        require(validRoots[proofRoot], "Root not registered");

        // 2. Verify that the txHash in the proof matches the provided txHash
        for (uint i = 0; i < 32; i++) {
            require(uint8(input[i + 32]) == uint8(txHash[i]), "TxHash mismatch");
        }

        // 3. Verify the ZK proof
        require(verifier.verifyProof(a, b, c, input), "Invalid ZK proof");

        // 4. Check for replay
        require(!processedTxs[txHash], "Transaction already processed");

        // 5. Mark as processed and mint
        processedTxs[txHash] = true;
        
        emit Mint(to, amount, txHash);
    }
}
