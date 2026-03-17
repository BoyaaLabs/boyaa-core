// Integration tests require a real RPC node; run only when BOYAA_RPC_URL is set, otherwise skipped.
// Use case: verify client connectivity (block number, chain ID, nonce, etc.), optional in CI or before release.
// Run: BOYAA_RPC_URL=https://rpc.boyaa.xyz go test -v ./tests/...
package tests

import (
	"context"
	"os"
	"testing"

	"github.com/BoyaaLabs/boyaa-core/pkg/client"
	"github.com/BoyaaLabs/boyaa-core/pkg/transaction"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getRPCURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("BOYAA_RPC_URL")
	if url == "" {
		t.Skip("BOYAA_RPC_URL not set, skipping integration test")
	}
	return url
}

// TestIntegration_GetBlockNumber verifies connectivity and eth_blockNumber parsing.
func TestIntegration_GetBlockNumber(t *testing.T) {
	rpcURL := getRPCURL(t)
	c := client.New(rpcURL)
	ctx := context.Background()

	blockNum, err := c.GetBlockNumber(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, blockNum, uint64(0), "block number should be non-negative")
}

// TestIntegration_GetChainID verifies chain ID matches mainnet constant (266).
func TestIntegration_GetChainID(t *testing.T) {
	rpcURL := getRPCURL(t)
	c := client.New(rpcURL)
	ctx := context.Background()

	chainID, err := c.GetChainID(ctx)
	require.NoError(t, err)
	assert.Equal(t, uint64(transaction.ChainIdMainnet), chainID, "expected Boyaa mainnet chain ID 266")
}

// TestIntegration_GetTransactionCount verifies eth_getTransactionCount call and hex parsing.
func TestIntegration_GetTransactionCount(t *testing.T) {
	rpcURL := getRPCURL(t)
	c := client.New(rpcURL)
	ctx := context.Background()

	addr := "0x0000000000000000000000000000000000000001"
	nonce, err := c.GetTransactionCount(ctx, addr)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, nonce, uint64(0))
}

// TestIntegration_RPCURL verifies Client stores and returns the configured RPC URL.
func TestIntegration_RPCURL(t *testing.T) {
	rpcURL := getRPCURL(t)
	c := client.New(rpcURL)
	assert.Equal(t, rpcURL, c.RPCURL())
}
