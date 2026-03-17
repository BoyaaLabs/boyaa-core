package keychain

import (
	"fmt"

	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/BoyaaLabs/boyaa-core/pkg/transaction"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const (
	KeychainSignatureType   = 0x04
	InnerSignatureLength    = 65
	KeychainSignatureLength = 86
	AccountKeychainAddress  = "0xAAAAAAAA00000000000000000000000000000000" // TODO(boyaa): replace with actual AccountKeychain precompile
)

// BuildKeychainSignature builds Keychain V2 signature: 0x04 || root_account(20) || inner_sig(65).
func BuildKeychainSignature(innerSig *signer.Signature, rootAccount common.Address) []byte {
	result := make([]byte, KeychainSignatureLength)
	result[0] = KeychainSignatureType
	copy(result[1:21], rootAccount.Bytes())
	rBytes := innerSig.R.Bytes()
	copy(result[21+(32-len(rBytes)):53], rBytes)
	sBytes := innerSig.S.Bytes()
	copy(result[53+(32-len(sBytes)):85], sBytes)
	result[85] = innerSig.YParity
	return result
}

// SignWithAccessKey signs the transaction with an access key (Keychain V2).
func SignWithAccessKey(tx *transaction.Tx, accessKeySigner *signer.Signer, rootAccount common.Address) error {
	if err := tx.Validate(); err != nil {
		return err
	}
	tx.From = rootAccount

	sigHash, err := transaction.GetSignPayload(tx)
	if err != nil {
		return fmt.Errorf("failed to get sign payload: %w", err)
	}
	v2Input := make([]byte, 0, 1+32+20)
	v2Input = append(v2Input, KeychainSignatureType)
	v2Input = append(v2Input, sigHash.Bytes()...)
	v2Input = append(v2Input, rootAccount.Bytes()...)
	signingHash := crypto.Keccak256Hash(v2Input)

	innerSig, err := accessKeySigner.Sign(signingHash)
	if err != nil {
		return fmt.Errorf("failed to sign with access key: %w", err)
	}
	keychainSig := BuildKeychainSignature(innerSig, rootAccount)
	tx.Signature = &signer.SignatureEnvelope{
		Type: "keychain",
		Raw:  keychainSig,
	}
	return nil
}

// ParseKeychainSignature parses a Keychain signature into type, root account, and inner signature.
func ParseKeychainSignature(sig []byte) (sigType byte, rootAccount common.Address, innerSig *signer.Signature, err error) {
	if len(sig) != KeychainSignatureLength {
		return 0, common.Address{}, nil, fmt.Errorf("invalid keychain signature length: expected %d, got %d", KeychainSignatureLength, len(sig))
	}
	sigType = sig[0]
	if sigType != KeychainSignatureType {
		return 0, common.Address{}, nil, fmt.Errorf("invalid keychain signature type: expected 0x%02x, got 0x%02x", KeychainSignatureType, sigType)
	}
	rootAccount = common.BytesToAddress(sig[1:21])
	innerSig = signer.NewSignature(
		byteSliceToBigInt(sig[21:53]),
		byteSliceToBigInt(sig[53:85]),
		sig[85],
	)
	return sigType, rootAccount, innerSig, nil
}

// VerifyAccessKeySignature verifies the Keychain signature and returns access key address and root account.
func VerifyAccessKeySignature(tx *transaction.Tx) (accessKeyAddr, rootAccount common.Address, err error) {
	if tx.Signature == nil {
		return common.Address{}, common.Address{}, fmt.Errorf("transaction has no signature")
	}
	if tx.Signature.Type != "keychain" || tx.Signature.Raw == nil {
		return common.Address{}, common.Address{}, fmt.Errorf("signature is not a keychain signature")
	}
	_, rootAccount, innerSig, err := ParseKeychainSignature(tx.Signature.Raw)
	if err != nil {
		return common.Address{}, common.Address{}, fmt.Errorf("failed to parse keychain signature: %w", err)
	}
	txCopy := *tx
	txCopy.From = rootAccount
	txCopy.Signature = nil
	sigHash, err := transaction.GetSignPayload(&txCopy)
	if err != nil {
		return common.Address{}, common.Address{}, fmt.Errorf("failed to get sign payload: %w", err)
	}
	v2Input := make([]byte, 0, 1+32+20)
	v2Input = append(v2Input, KeychainSignatureType)
	v2Input = append(v2Input, sigHash.Bytes()...)
	v2Input = append(v2Input, rootAccount.Bytes()...)
	signingHash := crypto.Keccak256Hash(v2Input)
	accessKeyAddr, err = signer.RecoverAddress(signingHash, innerSig)
	if err != nil {
		return common.Address{}, common.Address{}, fmt.Errorf("failed to recover access key address: %w", err)
	}
	return accessKeyAddr, rootAccount, nil
}
