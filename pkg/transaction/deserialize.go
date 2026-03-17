package transaction

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/rlp"
)

// Deserialize parses a serialized transaction (prefix 0x76).
// RLP layout: [chainId, maxPriorityFeePerGas, maxFeePerGas, gas, calls, accessList,
// nonceKey, nonce, validBefore, validAfter, feePayerSignatureOrSender, authorizationList, signatureEnvelope]
func Deserialize(serialized string) (*Tx, error) {
	serialized = strings.TrimPrefix(serialized, "0x")

	if len(serialized) < 2 {
		return nil, fmt.Errorf("%w: too short", ErrInvalidTransaction)
	}

	if !strings.HasPrefix(serialized, "76") {
		return nil, fmt.Errorf("%w: expected prefix 0x76, got 0x%s", ErrInvalidTransactionType, serialized[:2])
	}

	serialized = serialized[2:]

	// Strip optional sender+marker suffix (e.g. fee payer format)
	if strings.HasSuffix(serialized, "feefeefeefee") && len(serialized) >= 52 {
		serialized = serialized[:len(serialized)-52]
	}

	rlpBytes, err := hex.DecodeString(serialized)
	if err != nil {
		return nil, fmt.Errorf("failed to decode hex: %w", err)
	}

	var raw []interface{}
	if err := rlp.DecodeBytes(rlpBytes, &raw); err != nil {
		return nil, fmt.Errorf("failed to decode RLP: %w", err)
	}

	if len(raw) != 12 && len(raw) != 13 {
		return nil, fmt.Errorf("invalid RLP structure: expected 12 or 13 fields, got %d", len(raw))
	}

	tx := New()

	if chainID, ok := raw[0].([]byte); ok && len(chainID) > 0 {
		tx.ChainID = new(big.Int).SetBytes(chainID)
	}
	if maxPriorityFeePerGas, ok := raw[1].([]byte); ok && len(maxPriorityFeePerGas) > 0 {
		tx.MaxPriorityFeePerGas = new(big.Int).SetBytes(maxPriorityFeePerGas)
	}
	if maxFeePerGas, ok := raw[2].([]byte); ok && len(maxFeePerGas) > 0 {
		tx.MaxFeePerGas = new(big.Int).SetBytes(maxFeePerGas)
	}
	if gas, ok := raw[3].([]byte); ok && len(gas) > 0 {
		tx.Gas = new(big.Int).SetBytes(gas).Uint64()
	}
	if callsRaw, ok := raw[4].([]interface{}); ok {
		calls, err := decodeCalls(callsRaw)
		if err != nil {
			return nil, fmt.Errorf("failed to decode calls: %w", err)
		}
		tx.Calls = calls
	}
	if accessListRaw, ok := raw[5].([]interface{}); ok {
		accessList, err := decodeAccessList(accessListRaw)
		if err != nil {
			return nil, fmt.Errorf("failed to decode access list: %w", err)
		}
		tx.AccessList = accessList
	}
	if nonceKey, ok := raw[6].([]byte); ok && len(nonceKey) > 0 {
		tx.NonceKey = new(big.Int).SetBytes(nonceKey)
	}
	if nonce, ok := raw[7].([]byte); ok && len(nonce) > 0 {
		tx.Nonce = new(big.Int).SetBytes(nonce).Uint64()
	}
	if validBefore, ok := raw[8].([]byte); ok && len(validBefore) > 0 {
		tx.ValidBefore = new(big.Int).SetBytes(validBefore).Uint64()
	}
	if validAfter, ok := raw[9].([]byte); ok && len(validAfter) > 0 {
		tx.ValidAfter = new(big.Int).SetBytes(validAfter).Uint64()
	}

	if feePayerSigRaw, ok := raw[10].([]byte); ok {
		if len(feePayerSigRaw) == 1 && feePayerSigRaw[0] == 0x00 {
			tx.FeePayerSignature = nil
			tx.AwaitingFeePayer = true
		}
	} else if feePayerSigTuple, ok := raw[10].([]interface{}); ok && len(feePayerSigTuple) == 3 {
		sig, err := decodeSignature(feePayerSigTuple)
		if err != nil {
			return nil, fmt.Errorf("failed to decode fee payer signature: %w", err)
		}
		tx.FeePayerSignature = sig
	}

	if len(raw) > 12 {
		if sigEnvelopeRaw, ok := raw[12].([]byte); ok && len(sigEnvelopeRaw) > 0 {
			sigEnvelope, err := decodeSignatureEnvelope(sigEnvelopeRaw)
			if err != nil {
				return nil, fmt.Errorf("failed to decode signature envelope: %w", err)
			}
			tx.Signature = sigEnvelope
		}
	}

	return tx, nil
}

func decodeCalls(callsRaw []interface{}) ([]Call, error) {
	calls := make([]Call, 0, len(callsRaw))

	for i, callRaw := range callsRaw {
		callTuple, ok := callRaw.([]interface{})
		if !ok {
			return nil, fmt.Errorf("call %d is not a tuple", i)
		}
		if len(callTuple) != 3 {
			return nil, fmt.Errorf("call %d has invalid length: expected 3, got %d", i, len(callTuple))
		}

		call := Call{Value: big.NewInt(0), Data: []byte{}}
		if to, ok := callTuple[0].([]byte); ok && len(to) > 0 {
			addr := common.BytesToAddress(to)
			call.To = &addr
		}
		if value, ok := callTuple[1].([]byte); ok && len(value) > 0 {
			call.Value = new(big.Int).SetBytes(value)
		}
		if data, ok := callTuple[2].([]byte); ok {
			call.Data = data
		}
		calls = append(calls, call)
	}

	return calls, nil
}

func decodeAccessList(accessListRaw []interface{}) (AccessList, error) {
	accessList := make(AccessList, 0, len(accessListRaw))

	for i, tupleRaw := range accessListRaw {
		tuple, ok := tupleRaw.([]interface{})
		if !ok {
			return nil, fmt.Errorf("access list entry %d is not a tuple", i)
		}
		if len(tuple) != 2 {
			return nil, fmt.Errorf("access list entry %d has invalid length: expected 2, got %d", i, len(tuple))
		}

		addressBytes, ok := tuple[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("access list entry %d address is not bytes", i)
		}
		address := common.BytesToAddress(addressBytes)

		storageKeysRaw, ok := tuple[1].([]interface{})
		if !ok {
			return nil, fmt.Errorf("access list entry %d storage keys is not an array", i)
		}
		storageKeys := make([]common.Hash, 0, len(storageKeysRaw))
		for j, keyRaw := range storageKeysRaw {
			keyBytes, ok := keyRaw.([]byte)
			if !ok {
				return nil, fmt.Errorf("access list entry %d storage key %d is not bytes", i, j)
			}
			storageKeys = append(storageKeys, common.BytesToHash(keyBytes))
		}
		accessList = append(accessList, AccessTuple{Address: address, StorageKeys: storageKeys})
	}

	return accessList, nil
}

const maxSignatureScalarBytes = 32

func decodeSignature(sigTuple []interface{}) (*signer.Signature, error) {
	if len(sigTuple) != 3 {
		return nil, fmt.Errorf("invalid signature tuple length: expected 3, got %d", len(sigTuple))
	}

	yParityBytes, ok := sigTuple[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("yParity is not bytes")
	}
	var yParity uint8
	if len(yParityBytes) > 0 {
		yParity = yParityBytes[0]
		if yParity >= 27 {
			yParity -= 27
		}
	}
	if yParity > 1 {
		return nil, fmt.Errorf("invalid yParity: must be 0 or 1, got %d", yParity)
	}

	rBytes, ok := sigTuple[1].([]byte)
	if !ok {
		return nil, fmt.Errorf("r is not bytes")
	}
	if len(rBytes) > maxSignatureScalarBytes {
		return nil, fmt.Errorf("r exceeds maximum size: got %d bytes, max %d", len(rBytes), maxSignatureScalarBytes)
	}
	r := new(big.Int).SetBytes(rBytes)

	sBytes, ok := sigTuple[2].([]byte)
	if !ok {
		return nil, fmt.Errorf("s is not bytes")
	}
	if len(sBytes) > maxSignatureScalarBytes {
		return nil, fmt.Errorf("s exceeds maximum size: got %d bytes, max %d", len(sBytes), maxSignatureScalarBytes)
	}
	s := new(big.Int).SetBytes(sBytes)

	return signer.NewSignature(r, s, yParity), nil
}

func decodeSignatureEnvelope(envelopeBytes []byte) (*signer.SignatureEnvelope, error) {
	if len(envelopeBytes) == 0 {
		return nil, nil
	}

	if len(envelopeBytes) == 65 {
		r := new(big.Int).SetBytes(envelopeBytes[0:32])
		s := new(big.Int).SetBytes(envelopeBytes[32:64])
		yParity := uint8(envelopeBytes[64])
		if yParity >= 27 {
			yParity -= 27
		}
		if yParity > 1 {
			return nil, fmt.Errorf("invalid yParity in signature envelope: must be 0 or 1, got %d", yParity)
		}
		return &signer.SignatureEnvelope{
			Type:      "secp256k1",
			Signature: signer.NewSignature(r, s, yParity),
		}, nil
	}

	if len(envelopeBytes) < 1 {
		return nil, fmt.Errorf("signature envelope too short")
	}

	typePrefix := envelopeBytes[0]
	switch typePrefix {
	case 0x01:
		if len(envelopeBytes) != 130 {
			return nil, fmt.Errorf("invalid P256 signature length: expected 130, got %d", len(envelopeBytes))
		}
		return &signer.SignatureEnvelope{Type: "p256", Raw: envelopeBytes}, nil
	case 0x02:
		if len(envelopeBytes) < 129 || len(envelopeBytes) > 2049 {
			return nil, fmt.Errorf("invalid WebAuthn signature length: got %d, expected 129-2049", len(envelopeBytes))
		}
		return &signer.SignatureEnvelope{Type: "webauthn", Raw: envelopeBytes}, nil
	case 0x04:
		if len(envelopeBytes) != 86 {
			return nil, fmt.Errorf("invalid Keychain signature length: expected 86, got %d", len(envelopeBytes))
		}
		return &signer.SignatureEnvelope{Type: "keychain", Raw: envelopeBytes}, nil
	default:
		return nil, fmt.Errorf("unknown signature type prefix: 0x%02x", typePrefix)
	}
}
