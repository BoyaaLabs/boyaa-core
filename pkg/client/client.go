package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/BoyaaLabs/boyaa-core/pkg/transaction"
)

const (
	methodSendRawTransaction     = "eth_sendRawTransaction"
	methodSendRawTransactionSync = "eth_sendRawTransactionSync"
	defaultTimeout               = 30 * time.Second
)

// Client is the HTTP JSON-RPC client for Boyaa chain.
type Client struct {
	rpcURL     string
	username   string
	password   string
	httpClient *http.Client
}

// Option configures the Client.
type Option func(*Client)

// WithAuth sets HTTP basic auth.
func WithAuth(username, password string) Option {
	return func(c *Client) {
		c.username = username
		c.password = password
	}
}

// WithTimeout sets HTTP timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// New creates a Boyaa RPC client.
func New(rpcURL string, opts ...Option) *Client {
	c := &Client{
		rpcURL: rpcURL,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// RPCURL returns the configured RPC URL.
func (c *Client) RPCURL() string {
	return c.rpcURL
}

// SignTransaction calls eth_signTransaction and returns the raw signed tx hex (optional; for node-side signing).
func (c *Client) SignTransaction(ctx context.Context, tx interface{}) (string, error) {
	request := NewJSONRPCRequest(1, "eth_signTransaction", tx)
	response, err := c.sendRequest(ctx, request)
	if err != nil {
		return "", fmt.Errorf("failed to send eth_signTransaction request to %s: %w", c.rpcURL, err)
	}
	if err := response.CheckError(); err != nil {
		return "", fmt.Errorf("eth_signTransaction: %w", err)
	}
	result, ok := response.Result.(map[string]interface{})
	if !ok {
		if signedTx, ok := response.Result.(string); ok {
			return signedTx, nil
		}
		return "", fmt.Errorf("unexpected result type: %T", response.Result)
	}
	signedTx, ok := result["raw"].(string)
	if !ok {
		return "", fmt.Errorf("missing 'raw' field in response")
	}
	return signedTx, nil
}

// SendRawTransaction broadcasts a raw transaction (hex with prefix 0x76).
func (c *Client) SendRawTransaction(ctx context.Context, serializedTx string) (string, error) {
	return c.SendRawTransactionWithMethod(ctx, methodSendRawTransaction, serializedTx)
}

// SendRawTransactionSync broadcasts and waits for the transaction to be included.
func (c *Client) SendRawTransactionSync(ctx context.Context, serializedTx string) (string, error) {
	return c.SendRawTransactionWithMethod(ctx, methodSendRawTransactionSync, serializedTx)
}

// SendRawTransactionWithMethod sends a raw transaction using the given RPC method.
func (c *Client) SendRawTransactionWithMethod(ctx context.Context, method, serializedTx string) (string, error) {
	request := NewJSONRPCRequest(1, method, serializedTx)
	response, err := c.sendRequest(ctx, request)
	if err != nil {
		return "", fmt.Errorf("failed to send %s request to %s: %w", method, c.rpcURL, err)
	}
	if err := response.CheckError(); err != nil {
		return "", fmt.Errorf("%s: %w", method, err)
	}
	txHash, ok := response.Result.(string)
	if !ok {
		return "", fmt.Errorf("unexpected result type: %T", response.Result)
	}
	return txHash, nil
}

// SendRequest sends an arbitrary JSON-RPC request.
func (c *Client) SendRequest(ctx context.Context, method string, params ...interface{}) (*JSONRPCResponse, error) {
	request := NewJSONRPCRequest(1, method, params...)
	return c.sendRequest(ctx, request)
}

func (c *Client) sendRequest(ctx context.Context, request *JSONRPCRequest) (*JSONRPCResponse, error) {
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}
	httpReq, err := c.newHTTPRequest(ctx, requestBody)
	if err != nil {
		return nil, err
	}
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer httpResp.Body.Close()

	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error %d: %s", httpResp.StatusCode, string(responseBody))
	}

	var response JSONRPCResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	return &response, nil
}

func (c *Client) newHTTPRequest(ctx context.Context, body []byte) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", c.rpcURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.username != "" || c.password != "" {
		req.SetBasicAuth(c.username, c.password)
	}
	return req, nil
}

func parseHexUint64(s string) (uint64, error) {
	return strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 64)
}

// GetTransactionCount returns the address nonce (default nonce key 0).
func (c *Client) GetTransactionCount(ctx context.Context, address string) (uint64, error) {
	response, err := c.SendRequest(ctx, "eth_getTransactionCount", address, "pending")
	if err != nil {
		return 0, err
	}
	if err := response.CheckError(); err != nil {
		return 0, err
	}
	nonceHex, ok := response.Result.(string)
	if !ok {
		return 0, fmt.Errorf("unexpected result type: %T", response.Result)
	}
	return parseHexUint64(nonceHex)
}

const getNonceSelector = "0x89535803"

// nonceManagerAddressStr is the Nonce Manager contract for 2D nonce queries; replace with actual deployment.
const nonceManagerAddressStr = "0x4E4F4E4345000000000000000000000000000000" // TODO(boyaa): replace with actual NonceManager

// GetNonce returns (address, nonceKey) nonce via Nonce Manager contract (2D nonce).
func (c *Client) GetNonce(ctx context.Context, address string, nonceKey *big.Int) (uint64, error) {
	if nonceKey == nil {
		nonceKey = big.NewInt(0)
	}
	addr := strings.TrimPrefix(address, "0x")
	paddedAddr := fmt.Sprintf("%064s", addr)
	paddedKey := fmt.Sprintf("%064s", nonceKey.Text(16))
	callData := getNonceSelector + paddedAddr + paddedKey
	callObject := map[string]string{
		"to":   nonceManagerAddressStr,
		"data": callData,
	}
	response, err := c.SendRequest(ctx, "eth_call", callObject, "latest")
	if err != nil {
		return 0, err
	}
	if err := response.CheckError(); err != nil {
		return 0, err
	}
	resultHex, ok := response.Result.(string)
	if !ok {
		return 0, fmt.Errorf("unexpected result type: %T", response.Result)
	}
	return parseHexUint64(resultHex)
}

// GetTransactionByHash queries a transaction by its hash and returns a *transaction.Tx
// with both core fields and RPC context fields (TxHash, BlockHash, BlockNumber, etc.) populated.
func (c *Client) GetTransactionByHash(ctx context.Context, txHash string) (*transaction.Tx, error) {
	response, err := c.SendRequest(ctx, "eth_getTransactionByHash", txHash)
	if err != nil {
		return nil, err
	}
	if err := response.CheckError(); err != nil {
		return nil, err
	}
	if response.Result == nil {
		return nil, nil
	}
	resultBytes, err := json.Marshal(response.Result)
	if err != nil {
		return nil, fmt.Errorf("failed to re-marshal result: %w", err)
	}
	var tx transaction.Tx
	if err := json.Unmarshal(resultBytes, &tx); err != nil {
		return nil, fmt.Errorf("failed to unmarshal transaction: %w", err)
	}
	return &tx, nil
}

// GetTransactionReceipt fetches the full receipt by tx hash.
func (c *Client) GetTransactionReceipt(ctx context.Context, txHash string) (*transaction.TransactionReceipt, error) {
	response, err := c.SendRequest(ctx, "eth_getTransactionReceipt", txHash)
	if err != nil {
		return nil, err
	}
	if err := response.CheckError(); err != nil {
		return nil, err
	}
	if response.Result == nil {
		return nil, nil
	}
	resultBytes, err := json.Marshal(response.Result)
	if err != nil {
		return nil, fmt.Errorf("failed to re-marshal result: %w", err)
	}
	var receipt transaction.TransactionReceipt
	if err := json.Unmarshal(resultBytes, &receipt); err != nil {
		return nil, fmt.Errorf("failed to unmarshal receipt: %w", err)
	}
	return &receipt, nil
}

// GetBlockNumber returns the current block number.
func (c *Client) GetBlockNumber(ctx context.Context) (uint64, error) {
	response, err := c.SendRequest(ctx, "eth_blockNumber")
	if err != nil {
		return 0, err
	}
	if err := response.CheckError(); err != nil {
		return 0, err
	}
	blockNumHex, ok := response.Result.(string)
	if !ok {
		return 0, fmt.Errorf("unexpected result type: %T", response.Result)
	}
	return parseHexUint64(blockNumHex)
}

// GetChainID returns the chain ID from the node.
func (c *Client) GetChainID(ctx context.Context) (uint64, error) {
	response, err := c.SendRequest(ctx, "eth_chainId")
	if err != nil {
		return 0, err
	}
	if err := response.CheckError(); err != nil {
		return 0, err
	}
	chainIDHex, ok := response.Result.(string)
	if !ok {
		return 0, fmt.Errorf("unexpected result type: %T", response.Result)
	}
	return parseHexUint64(chainIDHex)
}

// SendBatch sends multiple JSON-RPC requests in one HTTP call.
func (c *Client) SendBatch(ctx context.Context, batch *BatchRequest) ([]*JSONRPCResponse, error) {
	if batch.Len() == 0 {
		return []*JSONRPCResponse{}, nil
	}
	requestBody, err := json.Marshal(batch.Requests())
	if err != nil {
		return nil, fmt.Errorf("failed to marshal batch request: %w", err)
	}
	httpReq, err := c.newHTTPRequest(ctx, requestBody)
	if err != nil {
		return nil, err
	}
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send batch request: %w", err)
	}
	defer httpResp.Body.Close()

	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read batch response body: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error %d: %s", httpResp.StatusCode, string(responseBody))
	}
	var responses []*JSONRPCResponse
	if err := json.Unmarshal(responseBody, &responses); err != nil {
		return nil, fmt.Errorf("failed to unmarshal batch response: %w", err)
	}
	return responses, nil
}
