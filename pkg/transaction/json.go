package transaction

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/ethereum/go-ethereum/common"
)

// hex encoding helpers

func encodeBigIntHex(n *big.Int) string {
	if n == nil || n.Sign() == 0 {
		return "0x0"
	}
	return "0x" + n.Text(16)
}

func encodeUint64Hex(n uint64) string {
	if n == 0 {
		return "0x0"
	}
	return fmt.Sprintf("0x%x", n)
}

func encodeBytesHex(b []byte) string {
	if len(b) == 0 {
		return "0x"
	}
	return "0x" + hex.EncodeToString(b)
}

func encodeHashHex(h common.Hash) string {
	if h == (common.Hash{}) {
		return ""
	}
	return h.Hex()
}

func encodeAddressHex(a common.Address) string {
	if a == (common.Address{}) {
		return ""
	}
	return a.Hex()
}

// hex decoding helpers

func decodeBigIntHex(s string) (*big.Int, error) {
	if s == "" || s == "0x" || s == "0x0" {
		return big.NewInt(0), nil
	}
	s = strings.TrimPrefix(s, "0x")
	n, ok := new(big.Int).SetString(s, 16)
	if !ok {
		return nil, fmt.Errorf("invalid hex big.Int: %q", s)
	}
	return n, nil
}

func decodeUint64Hex(s string) (uint64, error) {
	if s == "" || s == "0x" || s == "0x0" {
		return 0, nil
	}
	n, ok := new(big.Int).SetString(strings.TrimPrefix(s, "0x"), 16)
	if !ok {
		return 0, fmt.Errorf("invalid hex uint64: %q", s)
	}
	return n.Uint64(), nil
}

func decodeBytesHex(s string) ([]byte, error) {
	if s == "" || s == "0x" {
		return []byte{}, nil
	}
	return hex.DecodeString(strings.TrimPrefix(s, "0x"))
}

// callJSON is the hex-encoded JSON representation of a Call.
type callJSON struct {
	To    string `json:"to"`
	Value string `json:"value"`
	Data  string `json:"data"`
}

// MarshalJSON encodes Call fields to hex strings.
func (c Call) MarshalJSON() ([]byte, error) {
	cj := callJSON{
		Value: encodeBigIntHex(c.Value),
		Data:  encodeBytesHex(c.Data),
	}
	if c.To != nil {
		cj.To = c.To.Hex()
	}
	return json.Marshal(cj)
}

// UnmarshalJSON decodes Call fields from hex strings.
func (c *Call) UnmarshalJSON(data []byte) error {
	var cj callJSON
	if err := json.Unmarshal(data, &cj); err != nil {
		return err
	}
	if cj.To != "" {
		addr := common.HexToAddress(cj.To)
		c.To = &addr
	}
	val, err := decodeBigIntHex(cj.Value)
	if err != nil {
		return fmt.Errorf("call value: %w", err)
	}
	c.Value = val
	b, err := decodeBytesHex(cj.Data)
	if err != nil {
		return fmt.Errorf("call data: %w", err)
	}
	c.Data = b
	return nil
}

// signatureJSON is the hex-encoded JSON representation of a Signature.
type signatureJSON struct {
	R       string `json:"r"`
	S       string `json:"s"`
	YParity string `json:"yParity"`
}

// signatureEnvelopeJSON is the JSON representation of a SignatureEnvelope.
type signatureEnvelopeJSON struct {
	Type      string         `json:"type"`
	Signature *signatureJSON `json:"signature,omitempty"`
	Raw       string         `json:"raw,omitempty"`
}

func encodeSignatureJSON(sig *signer.Signature) *signatureJSON {
	if sig == nil {
		return nil
	}
	return &signatureJSON{
		R:       encodeBigIntHex(sig.R),
		S:       encodeBigIntHex(sig.S),
		YParity: encodeUint64Hex(uint64(sig.YParity)),
	}
}

func decodeSignatureJSON(sj *signatureJSON) (*signer.Signature, error) {
	if sj == nil {
		return nil, nil
	}
	r, err := decodeBigIntHex(sj.R)
	if err != nil {
		return nil, fmt.Errorf("signature r: %w", err)
	}
	s, err := decodeBigIntHex(sj.S)
	if err != nil {
		return nil, fmt.Errorf("signature s: %w", err)
	}
	yp, err := decodeUint64Hex(sj.YParity)
	if err != nil {
		return nil, fmt.Errorf("signature yParity: %w", err)
	}
	return signer.NewSignature(r, s, uint8(yp)), nil
}

// accessTupleJSON is the hex-encoded JSON representation of an AccessTuple.
type accessTupleJSON struct {
	Address     string   `json:"address"`
	StorageKeys []string `json:"storageKeys"`
}

// txJSON is the intermediate hex-encoded JSON structure for Tx.
type txJSON struct {
	ChainID              string                 `json:"chainId"`
	MaxPriorityFeePerGas string                 `json:"maxPriorityFeePerGas"`
	MaxFeePerGas         string                 `json:"maxFeePerGas"`
	Gas                  string                 `json:"gas"`
	Calls                []callJSON             `json:"calls"`
	AccessList           []accessTupleJSON      `json:"accessList,omitempty"`
	NonceKey             string                 `json:"nonceKey"`
	Nonce                string                 `json:"nonce"`
	ValidBefore          string                 `json:"validBefore,omitempty"`
	ValidAfter           string                 `json:"validAfter,omitempty"`
	Signature            *signatureEnvelopeJSON `json:"signature,omitempty"`
	FeePayerSignature    *signatureJSON         `json:"feePayerSignature,omitempty"`
	From                 string                 `json:"from,omitempty"`

	// RPC query context
	Hash             string `json:"hash,omitempty"`
	BlockHash        string `json:"blockHash,omitempty"`
	BlockNumber      string `json:"blockNumber,omitempty"`
	TransactionIndex string `json:"transactionIndex,omitempty"`
	Type             string `json:"type,omitempty"`
	GasUsed          string `json:"gasUsed,omitempty"`
	Status           string `json:"status,omitempty"`
}

// MarshalJSON encodes a Tx to hex-formatted JSON (compatible with JSON-RPC).
func (tx Tx) MarshalJSON() ([]byte, error) {
	tj := txJSON{
		ChainID:              encodeBigIntHex(tx.ChainID),
		MaxPriorityFeePerGas: encodeBigIntHex(tx.MaxPriorityFeePerGas),
		MaxFeePerGas:         encodeBigIntHex(tx.MaxFeePerGas),
		Gas:                  encodeUint64Hex(tx.Gas),
		NonceKey:             encodeBigIntHex(tx.NonceKey),
		Nonce:                encodeUint64Hex(tx.Nonce),
	}

	if tx.ValidBefore > 0 {
		tj.ValidBefore = encodeUint64Hex(tx.ValidBefore)
	}
	if tx.ValidAfter > 0 {
		tj.ValidAfter = encodeUint64Hex(tx.ValidAfter)
	}

	// Calls
	tj.Calls = make([]callJSON, len(tx.Calls))
	for i, call := range tx.Calls {
		tj.Calls[i] = callJSON{
			Value: encodeBigIntHex(call.Value),
			Data:  encodeBytesHex(call.Data),
		}
		if call.To != nil {
			tj.Calls[i].To = call.To.Hex()
		}
	}

	// AccessList
	if len(tx.AccessList) > 0 {
		tj.AccessList = make([]accessTupleJSON, len(tx.AccessList))
		for i, at := range tx.AccessList {
			keys := make([]string, len(at.StorageKeys))
			for j, k := range at.StorageKeys {
				keys[j] = k.Hex()
			}
			tj.AccessList[i] = accessTupleJSON{
				Address:     at.Address.Hex(),
				StorageKeys: keys,
			}
		}
	}

	// Signature envelope
	if tx.Signature != nil {
		se := &signatureEnvelopeJSON{Type: tx.Signature.Type}
		if tx.Signature.Signature != nil {
			se.Signature = encodeSignatureJSON(tx.Signature.Signature)
		}
		if tx.Signature.Raw != nil {
			se.Raw = encodeBytesHex(tx.Signature.Raw)
		}
		tj.Signature = se
	}

	// Fee payer signature
	if tx.FeePayerSignature != nil {
		tj.FeePayerSignature = encodeSignatureJSON(tx.FeePayerSignature)
	}

	// From
	if tx.From != (common.Address{}) {
		tj.From = tx.From.Hex()
	}

	// RPC context fields
	if h := encodeHashHex(tx.TxHash); h != "" {
		tj.Hash = h
	}
	if h := encodeHashHex(tx.BlockHash); h != "" {
		tj.BlockHash = h
	}
	if tx.BlockNumber != nil && tx.BlockNumber.Sign() > 0 {
		tj.BlockNumber = encodeBigIntHex(tx.BlockNumber)
	}
	if tx.TransactionIndex > 0 {
		tj.TransactionIndex = encodeUint64Hex(tx.TransactionIndex)
	}
	if tx.TxType > 0 {
		tj.Type = encodeUint64Hex(tx.TxType)
	}
	if tx.GasUsed > 0 {
		tj.GasUsed = encodeUint64Hex(tx.GasUsed)
	}
	if tx.Status > 0 {
		tj.Status = encodeUint64Hex(tx.Status)
	}

	return json.Marshal(tj)
}

// UnmarshalJSON decodes a Tx from hex-formatted JSON (compatible with JSON-RPC).
func (tx *Tx) UnmarshalJSON(data []byte) error {
	var tj txJSON
	if err := json.Unmarshal(data, &tj); err != nil {
		return err
	}

	var err error

	// Core fields
	tx.ChainID, err = decodeBigIntHex(tj.ChainID)
	if err != nil {
		return fmt.Errorf("chainId: %w", err)
	}
	tx.MaxPriorityFeePerGas, err = decodeBigIntHex(tj.MaxPriorityFeePerGas)
	if err != nil {
		return fmt.Errorf("maxPriorityFeePerGas: %w", err)
	}
	tx.MaxFeePerGas, err = decodeBigIntHex(tj.MaxFeePerGas)
	if err != nil {
		return fmt.Errorf("maxFeePerGas: %w", err)
	}
	tx.Gas, err = decodeUint64Hex(tj.Gas)
	if err != nil {
		return fmt.Errorf("gas: %w", err)
	}
	tx.NonceKey, err = decodeBigIntHex(tj.NonceKey)
	if err != nil {
		return fmt.Errorf("nonceKey: %w", err)
	}
	tx.Nonce, err = decodeUint64Hex(tj.Nonce)
	if err != nil {
		return fmt.Errorf("nonce: %w", err)
	}
	tx.ValidBefore, err = decodeUint64Hex(tj.ValidBefore)
	if err != nil {
		return fmt.Errorf("validBefore: %w", err)
	}
	tx.ValidAfter, err = decodeUint64Hex(tj.ValidAfter)
	if err != nil {
		return fmt.Errorf("validAfter: %w", err)
	}

	// Calls
	tx.Calls = make([]Call, len(tj.Calls))
	for i, cj := range tj.Calls {
		c := Call{}
		if cj.To != "" {
			addr := common.HexToAddress(cj.To)
			c.To = &addr
		}
		c.Value, err = decodeBigIntHex(cj.Value)
		if err != nil {
			return fmt.Errorf("calls[%d].value: %w", i, err)
		}
		c.Data, err = decodeBytesHex(cj.Data)
		if err != nil {
			return fmt.Errorf("calls[%d].data: %w", i, err)
		}
		tx.Calls[i] = c
	}

	// AccessList
	if len(tj.AccessList) > 0 {
		tx.AccessList = make(AccessList, len(tj.AccessList))
		for i, atj := range tj.AccessList {
			keys := make([]common.Hash, len(atj.StorageKeys))
			for j, k := range atj.StorageKeys {
				keys[j] = common.HexToHash(k)
			}
			tx.AccessList[i] = AccessTuple{
				Address:     common.HexToAddress(atj.Address),
				StorageKeys: keys,
			}
		}
	}

	// Signature
	if tj.Signature != nil {
		envelope := &signer.SignatureEnvelope{Type: tj.Signature.Type}
		if tj.Signature.Signature != nil {
			sig, err := decodeSignatureJSON(tj.Signature.Signature)
			if err != nil {
				return fmt.Errorf("signature: %w", err)
			}
			envelope.Signature = sig
		}
		if tj.Signature.Raw != "" {
			raw, err := decodeBytesHex(tj.Signature.Raw)
			if err != nil {
				return fmt.Errorf("signature raw: %w", err)
			}
			envelope.Raw = raw
		}
		tx.Signature = envelope
	}

	// FeePayerSignature
	if tj.FeePayerSignature != nil {
		sig, err := decodeSignatureJSON(tj.FeePayerSignature)
		if err != nil {
			return fmt.Errorf("feePayerSignature: %w", err)
		}
		tx.FeePayerSignature = sig
	}

	// From
	if tj.From != "" {
		tx.From = common.HexToAddress(tj.From)
	}

	// RPC context fields
	if tj.Hash != "" {
		tx.TxHash = common.HexToHash(tj.Hash)
	}
	if tj.BlockHash != "" {
		tx.BlockHash = common.HexToHash(tj.BlockHash)
	}
	if tj.BlockNumber != "" {
		tx.BlockNumber, err = decodeBigIntHex(tj.BlockNumber)
		if err != nil {
			return fmt.Errorf("blockNumber: %w", err)
		}
	}
	tx.TransactionIndex, err = decodeUint64Hex(tj.TransactionIndex)
	if err != nil {
		return fmt.Errorf("transactionIndex: %w", err)
	}
	tx.TxType, err = decodeUint64Hex(tj.Type)
	if err != nil {
		return fmt.Errorf("type: %w", err)
	}
	tx.GasUsed, err = decodeUint64Hex(tj.GasUsed)
	if err != nil {
		return fmt.Errorf("gasUsed: %w", err)
	}
	tx.Status, err = decodeUint64Hex(tj.Status)
	if err != nil {
		return fmt.Errorf("status: %w", err)
	}

	return nil
}
