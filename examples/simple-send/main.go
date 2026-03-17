// simple-send demonstrates the minimal on-chain transfer flow:
// read RPC, private key, and recipient from env → get nonce → build a single Call tx with Builder → sign → serialize → send.
// Use case: single transfer from wallet/app, or first-time SDK integration reference.
package main

import (
	"context"
	"log"
	"math/big"
	"os"
	"strconv"

	"github.com/BoyaaLabs/boyaa-core/pkg/client"
	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/BoyaaLabs/boyaa-core/pkg/transaction"
	"github.com/ethereum/go-ethereum/common"
)

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	i, _ := strconv.ParseInt(v, 10, 64)
	return i
}

func main() {
	// Read config from env for local or CI (mainnet/testnet switch)
	rpcURL := getEnv("BOYAA_RPC_URL", transaction.RpcUrlMainnet)
	rpcUsername := getEnv("BOYAA_RPC_USERNAME", "")
	rpcPassword := getEnv("BOYAA_RPC_PASSWORD", "")
	privateKey := getEnv("BOYAA_PRIVATE_KEY", "")
	chainID := getEnvInt64("BOYAA_CHAIN_ID", int64(transaction.ChainIdMainnet))
	recipientAddress := getEnv("BOYAA_RECIPIENT_ADDRESS", "")

	if privateKey == "" {
		log.Fatal("BOYAA_PRIVATE_KEY environment variable is required")
	}
	if recipientAddress == "" {
		log.Fatal("BOYAA_RECIPIENT_ADDRESS environment variable is required")
	}

	// Create signer from private key; used for signing and recovering sender address
	sgn, err := signer.NewSigner(privateKey)
	if err != nil {
		log.Fatalf("Failed to create signer: %v", err)
	}
	log.Printf("Sender address: %s", sgn.Address().Hex())

	var rpcClient *client.Client
	if rpcUsername != "" && rpcPassword != "" {
		rpcClient = client.New(rpcURL, client.WithAuth(rpcUsername, rpcPassword))
	} else {
		rpcClient = client.New(rpcURL)
	}

	ctx := context.Background()
	// Default nonce channel (NonceKey=0); GetTransactionCount is enough for sequential sends
	nonce, err := rpcClient.GetTransactionCount(ctx, sgn.Address().Hex())
	if err != nil {
		log.Fatalf("Failed to get nonce: %v", err)
	}

	// Builder: one call to recipient; value=0 and empty data = plain transfer
	tx := transaction.NewBuilder(big.NewInt(chainID)).
		SetNonce(nonce).
		SetGas(100000).
		SetMaxFeePerGas(big.NewInt(10000000000)).
		SetMaxPriorityFeePerGas(big.NewInt(1000000000)).
		AddCall(common.HexToAddress(recipientAddress), big.NewInt(0), []byte{}).
		Build()

	if err = transaction.SignTransaction(tx, sgn); err != nil {
		log.Fatalf("Failed to sign transaction: %v", err)
	}

	// Serialize to 0x76-prefixed hex for RPC send
	serialized, err := transaction.Serialize(tx, nil)
	if err != nil {
		log.Fatalf("Failed to serialize transaction: %v", err)
	}
	log.Printf("Serialized transaction: %s", serialized)

	txHash, err := rpcClient.SendRawTransaction(ctx, serialized)
	if err != nil {
		log.Fatalf("Failed to send transaction: %v", err)
	}
	log.Printf("Transaction sent successfully! Hash: %s", txHash)
}
