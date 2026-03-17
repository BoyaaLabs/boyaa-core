// Package client provides the HTTP JSON-RPC client for Boyaa chain.
//
// Example:
//
//	c := client.New(transaction.RpcUrlMainnet)
//	txHash, err := c.SendRawTransaction(ctx, serializedTx)
//	nonce, err := c.GetNonce(ctx, address, nonceKey)  // 2D nonce
package client
