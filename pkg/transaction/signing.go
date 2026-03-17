package transaction

import (
	"fmt"

	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// ComputeHash returns Keccak256 hash of the serialized transaction.
func ComputeHash(serialized string) (common.Hash, error) {
	serializedBytes, err := common.ParseHexOrString(serialized)
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to parse serialized transaction: %w", err)
	}
	return crypto.Keccak256Hash(serializedBytes), nil
}

// GetSignPayload returns the hash the sender should sign.
func GetSignPayload(tx *Tx) (common.Hash, error) {
	serialized, err := SerializeForSigning(tx)
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to serialize for signing: %w", err)
	}
	return ComputeHash(serialized)
}

// GetFeePayerSignPayload returns the hash the fee payer should sign (0x78 format).
func GetFeePayerSignPayload(tx *Tx, sender common.Address) (common.Hash, error) {
	serialized, err := SerializeForFeePayerSigning(tx, sender)
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to serialize for fee payer signing: %w", err)
	}
	return ComputeHash(serialized)
}

// SignTransaction signs the tx with the sender's private key.
func SignTransaction(tx *Tx, sgn *signer.Signer) error {
	if err := tx.Validate(); err != nil {
		return err
	}

	hash, err := GetSignPayload(tx)
	if err != nil {
		return fmt.Errorf("failed to get sign payload: %w", err)
	}

	sig, err := sgn.Sign(hash)
	if err != nil {
		return fmt.Errorf("failed to sign transaction: %w", err)
	}

	tx.Signature = signer.NewSignatureEnvelope(sig.R, sig.S, sig.YParity)
	tx.From = sgn.Address()

	return nil
}

// AddFeePayerSignature adds the fee payer signature (tx must already have sender signature).
func AddFeePayerSignature(tx *Tx, sgn *signer.Signer) error {
	if tx.Signature == nil {
		return ErrMissingSenderSignature
	}

	sender := tx.From
	if sender == (common.Address{}) {
		signPayload, err := GetSignPayload(tx)
		if err != nil {
			return fmt.Errorf("failed to get sign payload: %w", err)
		}
		recoveredSender, err := signer.RecoverAddress(signPayload, tx.Signature.Signature)
		if err != nil {
			return fmt.Errorf("failed to recover sender address: %w", err)
		}
		sender = recoveredSender
		tx.From = sender
	}

	hash, err := GetFeePayerSignPayload(tx, sender)
	if err != nil {
		return fmt.Errorf("failed to get fee payer sign payload: %w", err)
	}

	sig, err := sgn.Sign(hash)
	if err != nil {
		return fmt.Errorf("failed to sign as fee payer: %w", err)
	}

	tx.FeePayerSignature = sig
	return nil
}

// VerifySignature verifies the sender signature (secp256k1 only for off-chain ecrecover).
func VerifySignature(tx *Tx) (common.Address, error) {
	if tx.Signature == nil {
		return common.Address{}, ErrNoSignature
	}

	if tx.Signature.Type != "" && tx.Signature.Type != SignatureTypeSecp256k1 {
		return common.Address{}, fmt.Errorf("%w: %s (only secp256k1 can be verified off-chain)",
			ErrUnsupportedSignatureType, tx.Signature.Type)
	}

	if tx.Signature.Signature == nil {
		return common.Address{}, fmt.Errorf("signature envelope has no parsed signature")
	}

	hash, err := GetSignPayload(tx)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to get sign payload: %w", err)
	}

	address, err := signer.RecoverAddress(hash, tx.Signature.Signature)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to recover address: %w", err)
	}

	return address, nil
}

// VerifyFeePayerSignature verifies the fee payer signature.
func VerifyFeePayerSignature(tx *Tx, sender common.Address) (common.Address, error) {
	if tx.FeePayerSignature == nil {
		return common.Address{}, ErrNoFeePayerSignature
	}

	hash, err := GetFeePayerSignPayload(tx, sender)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to get fee payer sign payload: %w", err)
	}

	address, err := signer.RecoverAddress(hash, tx.FeePayerSignature)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to recover fee payer address: %w", err)
	}

	return address, nil
}

// VerifyDualSignatures verifies both sender and fee payer signatures.
func VerifyDualSignatures(tx *Tx) (sender, feePayer common.Address, err error) {
	sender, err = VerifySignature(tx)
	if err != nil {
		return common.Address{}, common.Address{}, fmt.Errorf("sender signature verification failed: %w", err)
	}

	feePayer, err = VerifyFeePayerSignature(tx, sender)
	if err != nil {
		return common.Address{}, common.Address{}, fmt.Errorf("fee payer signature verification failed: %w", err)
	}

	return sender, feePayer, nil
}
