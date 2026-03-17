// Gas sponsorship example: business uses SDK directly to build a sponsored
// transaction, sign with user key, add fee payer signature, and broadcast.
// Use case: user has no gas; business (fee payer) sponsors the gas cost using dual-signature on a 0x76 tx.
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
	rpcURL := getEnv("BOYAA_RPC_URL", transaction.RpcUrlMainnet)
	rpcUsername := getEnv("BOYAA_RPC_USERNAME", "")
	rpcPassword := getEnv("BOYAA_RPC_PASSWORD", "")
	chainID := getEnvInt64("BOYAA_CHAIN_ID", int64(transaction.ChainIdMainnet))
	userPrivateKey := getEnv("BOYAA_PRIVATE_KEY", "")
	feePayerPrivateKey := getEnv("BOYAA_FEE_PAYER_PRIVATE_KEY", "")
	recipientAddress := getEnv("BOYAA_RECIPIENT_ADDRESS", "")

	if userPrivateKey == "" {
		log.Fatal("BOYAA_USER_PRIVATE_KEY environment variable is required")
	}
	if feePayerPrivateKey == "" {
		log.Fatal("BOYAA_FEE_PAYER_PRIVATE_KEY environment variable is required")
	}
	if recipientAddress == "" {
		log.Fatal("BOYAA_RECIPIENT_ADDRESS environment variable is required")
	}

	userSigner, err := signer.NewSigner(userPrivateKey)
	if err != nil {
		log.Fatalf("Failed to create user signer: %v", err)
	}

	feePayerSigner, err := signer.NewSigner(feePayerPrivateKey)
	if err != nil {
		log.Fatalf("Failed to create fee payer signer: %v", err)
	}

	log.Printf("User address:      %s", userSigner.Address().Hex())
	log.Printf("Fee payer address:  %s", feePayerSigner.Address().Hex())

	var rpcClient *client.Client
	if rpcUsername != "" && rpcPassword != "" {
		rpcClient = client.New(rpcURL, client.WithAuth(rpcUsername, rpcPassword))
	} else {
		rpcClient = client.New(rpcURL)
	}

	ctx := context.Background()
	recipient := common.HexToAddress(recipientAddress)

	nonceKey := big.NewInt(1)
	nonce, err := rpcClient.GetNonce(ctx, userSigner.Address().Hex(), nonceKey)
	if err != nil {
		log.Fatalf("Failed to get nonce: %v", err)
	}
	log.Printf("User nonce (key=%d): %d", nonceKey.Int64(), nonce)

	// Build a sponsored transaction: SetSponsored(true) marks it as AwaitingFeePayer (0x76)
	tx := transaction.NewBuilder(big.NewInt(chainID)).
		SetNonceKey(nonceKey).
		SetNonce(nonce).
		SetGas(100000).
		SetMaxFeePerGas(big.NewInt(10000000000)).
		SetMaxPriorityFeePerGas(big.NewInt(1000000000)).
		SetSponsored(true).
		AddCall(recipient, big.NewInt(0), []byte{}).
		Build()

	log.Printf("Built sponsored tx: %s", tx)

	// User signs the transaction
	if err := transaction.SignTransaction(tx, userSigner); err != nil {
		log.Fatalf("Failed to sign transaction: %v", err)
	}
	log.Println("User signature added")

	// Fee payer adds co-signature
	tx.AwaitingFeePayer = false
	if err := transaction.AddFeePayerSignature(tx, feePayerSigner); err != nil {
		log.Fatalf("Failed to add fee payer signature: %v", err)
	}
	log.Printf("Fee payer signature added from: %s", feePayerSigner.Address().Hex())

	// Serialize the dual-signed transaction and broadcast
	rawTx, err := transaction.Serialize(tx, nil)
	if err != nil {
		log.Fatalf("Failed to serialize transaction: %v", err)
	}

	txHash, err := rpcClient.SendRawTransaction(ctx, rawTx)
	if err != nil {
		log.Fatalf("Failed to broadcast transaction: %v", err)
	}

	log.Printf("Transaction sent successfully: %s", txHash)
}
