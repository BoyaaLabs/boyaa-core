package transaction

import (
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/rlp"
)

// SerializeFormat specifies the serialization format.
type SerializeFormat int

const (
	FormatNormal   SerializeFormat = iota // prefix 0x76
	FormatFeePayer                        // prefix 0x78, for fee payer signing
)

func (f SerializeFormat) String() string {
	switch f {
	case FormatNormal:
		return "normal"
	case FormatFeePayer:
		return "feePayer"
	default:
		return fmt.Sprintf("unknown(%d)", f)
	}
}

// SerializeOptions configures serialization.
type SerializeOptions struct {
	Format     SerializeFormat // format
	Sender     common.Address  // sender (required for fee payer format)
	ForSigning bool            // whether used for signing hash
}

// Serialize serializes the tx to hex string (prefix 0x76 or 0x78).
func Serialize(tx *Tx, opts *SerializeOptions) (string, error) {
	if opts == nil {
		opts = &SerializeOptions{Format: FormatNormal}
	}

	rlpList, err := buildRLPList(tx, opts)
	if err != nil {
		return "", err
	}

	return encodeWithPrefix(rlpList, opts.Format)
}

func buildRLPList(tx *Tx, opts *SerializeOptions) ([]interface{}, error) {
	rlpList := make([]interface{}, 0, 13)

	rlpList = append(rlpList,
		bigIntToBytes(tx.ChainID),
		bigIntToBytes(tx.MaxPriorityFeePerGas),
		bigIntToBytes(tx.MaxFeePerGas),
		uint64ToBytes(tx.Gas),
	)

	callsRLP, err := encodeCalls(tx.Calls)
	if err != nil {
		return nil, fmt.Errorf("failed to encode calls: %w", err)
	}
	rlpList = append(rlpList, callsRLP)
	rlpList = append(rlpList, encodeAccessList(tx.AccessList))

	rlpList = append(rlpList,
		bigIntToBytes(tx.NonceKey),
		uint64ToBytes(tx.Nonce),
		uint64ToBytes(tx.ValidBefore),
		uint64ToBytes(tx.ValidAfter),
	)

	rlpList = append(rlpList, encodeFeePayerField(tx, opts))
	rlpList = append(rlpList, []interface{}{})

	if tx.Signature != nil {
		sigEnvelopeBytes, err := encodeSignatureEnvelope(tx.Signature)
		if err != nil {
			return nil, fmt.Errorf("failed to encode signature envelope: %w", err)
		}
		rlpList = append(rlpList, sigEnvelopeBytes)
	}

	return rlpList, nil
}

func encodeFeePayerField(tx *Tx, opts *SerializeOptions) interface{} {
	if opts.Format == FormatFeePayer {
		return opts.Sender.Bytes()
	}

	if tx.FeePayerSignature != nil {
		var yParityBytes []byte
		if tx.FeePayerSignature.YParity != 0 {
			yParityBytes = []byte{tx.FeePayerSignature.YParity}
		}
		return []interface{}{
			yParityBytes,
			tx.FeePayerSignature.R.Bytes(),
			tx.FeePayerSignature.S.Bytes(),
		}
	}

	if tx.AwaitingFeePayer {
		return []byte{0x00}
	}

	return []byte{}
}

func encodeWithPrefix(rlpList []interface{}, format SerializeFormat) (string, error) {
	rlpBytes, err := rlp.EncodeToBytes(rlpList)
	if err != nil {
		return "", fmt.Errorf("failed to encode RLP: %w", err)
	}

	prefix := "76"
	if format == FormatFeePayer {
		prefix = "78"
	}

	return "0x" + prefix + hex.EncodeToString(rlpBytes), nil
}

// SerializeForSigning produces serialized payload for sender signing (no signature included).
func SerializeForSigning(tx *Tx) (string, error) {
	txCopy := *tx
	txCopy.Signature = nil
	txCopy.FeePayerSignature = nil

	if tx.AwaitingFeePayer || tx.FeePayerSignature != nil {
		txCopy.AwaitingFeePayer = true
	}

	return Serialize(&txCopy, &SerializeOptions{Format: FormatNormal, ForSigning: true})
}

// SerializeForFeePayerSigning produces serialized payload for fee payer signing (0x78 prefix, includes sender address).
func SerializeForFeePayerSigning(tx *Tx, sender common.Address) (string, error) {
	if sender == (common.Address{}) {
		return "", fmt.Errorf("sender address is required for fee payer signing")
	}

	txCopy := *tx
	txCopy.Signature = nil
	txCopy.FeePayerSignature = nil

	return Serialize(&txCopy, &SerializeOptions{
		Format: FormatFeePayer,
		Sender: sender,
	})
}

func encodeCalls(calls []Call) ([]interface{}, error) {
	rlpCalls := make([]interface{}, 0, len(calls))

	for _, call := range calls {
		callTuple := make([]interface{}, 3)
		if call.To != nil {
			callTuple[0] = call.To.Bytes()
		} else {
			callTuple[0] = []byte{}
		}
		if call.Value != nil {
			callTuple[1] = call.Value.Bytes()
		} else {
			callTuple[1] = []byte{}
		}
		if call.Data != nil {
			callTuple[2] = call.Data
		} else {
			callTuple[2] = []byte{}
		}
		rlpCalls = append(rlpCalls, callTuple)
	}

	return rlpCalls, nil
}

func encodeAccessList(accessList AccessList) []interface{} {
	if len(accessList) == 0 {
		return []interface{}{}
	}

	rlpAccessList := make([]interface{}, 0, len(accessList))
	for _, tuple := range accessList {
		storageKeys := make([]interface{}, 0, len(tuple.StorageKeys))
		for _, key := range tuple.StorageKeys {
			storageKeys = append(storageKeys, key.Bytes())
		}
		rlpTuple := []interface{}{
			tuple.Address.Bytes(),
			storageKeys,
		}
		rlpAccessList = append(rlpAccessList, rlpTuple)
	}

	return rlpAccessList
}

func encodeSignatureEnvelope(envelope *signer.SignatureEnvelope) ([]byte, error) {
	if envelope == nil {
		return []byte{}, nil
	}

	if envelope.Type == "secp256k1" || envelope.Type == "" {
		if envelope.Signature == nil {
			return nil, fmt.Errorf("secp256k1 signature envelope has no parsed signature")
		}

		rBytes := envelope.Signature.R.Bytes()
		if len(rBytes) > 32 {
			return nil, fmt.Errorf("signature R exceeds 32 bytes: got %d", len(rBytes))
		}
		sBytes := envelope.Signature.S.Bytes()
		if len(sBytes) > 32 {
			return nil, fmt.Errorf("signature S exceeds 32 bytes: got %d", len(sBytes))
		}
		if envelope.Signature.YParity > 1 {
			return nil, fmt.Errorf("invalid yParity: must be 0 or 1, got %d", envelope.Signature.YParity)
		}

		result := make([]byte, 65)
		copy(result[32-len(rBytes):32], rBytes)
		copy(result[64-len(sBytes):64], sBytes)
		result[64] = envelope.Signature.YParity

		return result, nil
	}

	if envelope.Raw != nil {
		return envelope.Raw, nil
	}

	return nil, fmt.Errorf("signature envelope type %q has no raw bytes", envelope.Type)
}

func bigIntToBytes(n *big.Int) []byte {
	if n == nil || n.Sign() == 0 {
		return []byte{}
	}
	return n.Bytes()
}

func uint64ToBytes(n uint64) []byte {
	if n == 0 {
		return []byte{}
	}
	return new(big.Int).SetUint64(n).Bytes()
}
