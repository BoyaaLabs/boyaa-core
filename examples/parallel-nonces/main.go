// parallel-nonces demonstrates 2D nonce usage:
// fetch nonces for multiple NonceKeys in parallel, then build, sign, and send multiple txs concurrently without blocking.
// Use case: parallel submission of multiple txs from the same address (e.g. batch transfers, multi-call), avoiding single-channel nonce ordering.
package main

import (
	"context"
	"log"
	"math/big"
	"os"
	"strconv"
	"sync"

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

const (
	// Three NonceKeys as parallel channels, each with its own nonce sequence
	NonceKey1 = 1
	NonceKey2 = 2
	NonceKey3 = 3
)

func main() {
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
	recipient := common.HexToAddress(recipientAddress)
	nonceKeys := []*big.Int{big.NewInt(NonceKey1), big.NewInt(NonceKey2), big.NewInt(NonceKey3)}

	// Concurrently query on-chain NonceManager for current nonce per NonceKey
	nonces := make(map[int64]uint64)
	var mu sync.Mutex
	var wg sync.WaitGroup

	log.Println("Fetching nonces for each key...")
	for _, key := range nonceKeys {
		wg.Add(1)
		go func(nonceKey *big.Int) {
			defer wg.Done()
			nonce, err := rpcClient.GetNonce(ctx, sgn.Address().Hex(), nonceKey)
			if err != nil {
				log.Printf("Failed to get nonce for key %d: %v", nonceKey.Int64(), err)
				return
			}
			mu.Lock()
			nonces[nonceKey.Int64()] = nonce
			mu.Unlock()
			log.Printf("Nonce for key %d: %d", nonceKey.Int64(), nonce)
		}(key)
	}
	wg.Wait()

	if len(nonces) != len(nonceKeys) {
		log.Fatal("Failed to fetch all nonces")
	}

	results := make(chan string, len(nonceKeys))
	errors := make(chan error, len(nonceKeys))

	// Build, sign, and send per channel in parallel; goroutines do not depend on nonce order
	log.Println("Sending transactions in parallel...")
	for _, nonceKey := range nonceKeys {
		wg.Add(1)
		go func(key *big.Int, nonce uint64) {
			defer wg.Done()

			tx := transaction.NewBuilder(big.NewInt(chainID)).
				SetNonceKey(key).
				SetNonce(nonce).
				SetGas(100000).
				SetMaxFeePerGas(big.NewInt(10000000000)).
				SetMaxPriorityFeePerGas(big.NewInt(1000000000)).
				AddCall(recipient, big.NewInt(0), []byte{}).
				Build()

			if err := transaction.SignTransaction(tx, sgn); err != nil {
				errors <- err
				return
			}
			serialized, err := transaction.Serialize(tx, nil)
			if err != nil {
				errors <- err
				return
			}
			txHash, err := rpcClient.SendRawTransaction(ctx, serialized)
			if err != nil {
				errors <- err
				return
			}
			results <- txHash
			log.Printf("Transaction with nonce key %d sent: %s", key.Int64(), txHash)
		}(nonceKey, nonces[nonceKey.Int64()])
	}

	wg.Wait()
	close(results)
	close(errors)

	var successCount int
	for hash := range results {
		log.Printf("Success: %s", hash)
		successCount++
	}
	for err := range errors {
		log.Printf("Error: %v", err)
	}
	log.Printf("Sent %d/%d transactions in parallel", successCount, len(nonceKeys))
}
