package signer

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// Signer wraps an ECDSA private key for signing Boyaa chain transactions.
type Signer struct {
	privateKey *ecdsa.PrivateKey
	address    common.Address
}

// NewSigner creates a Signer from a hex-encoded private key.
func NewSigner(privateKeyHex string) (*Signer, error) {
	if !strings.HasPrefix(privateKeyHex, "0x") {
		privateKeyHex = "0x" + privateKeyHex
	}

	privateKeyBytes, err := hexutil.Decode(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to decode: %v", ErrInvalidPrivateKey, err)
	}

	privateKey, err := crypto.ToECDSA(privateKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to parse: %v", ErrInvalidPrivateKey, err)
	}

	address := crypto.PubkeyToAddress(privateKey.PublicKey)

	return &Signer{
		privateKey: privateKey,
		address:    address,
	}, nil
}

// NewSignerFromKey creates a Signer from an existing ECDSA private key.
func NewSignerFromKey(privateKey *ecdsa.PrivateKey) *Signer {
	address := crypto.PubkeyToAddress(privateKey.PublicKey)
	return &Signer{
		privateKey: privateKey,
		address:    address,
	}
}

// Address returns the signer's Ethereum address.
func (s *Signer) Address() common.Address {
	return s.address
}

// PrivateKey returns the underlying ECDSA private key.
func (s *Signer) PrivateKey() *ecdsa.PrivateKey {
	return s.privateKey
}

// Sign signs the hash with the private key, returns R, S, YParity.
func (s *Signer) Sign(hash common.Hash) (*Signature, error) {
	sigBytes, err := crypto.Sign(hash.Bytes(), s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}

	r := new(big.Int).SetBytes(sigBytes[:32])
	sigS := new(big.Int).SetBytes(sigBytes[32:64])
	yParity := sigBytes[64]

	return NewSignature(r, sigS, yParity), nil
}

// SignData hashes data with Keccak256 then signs.
func (s *Signer) SignData(data []byte) (*Signature, error) {
	hash := crypto.Keccak256Hash(data)
	return s.Sign(hash)
}

const maxScalarBytes = 32

// RecoverAddress recovers the signer address from hash and signature.
func RecoverAddress(hash common.Hash, sig *Signature) (common.Address, error) {
	if sig == nil {
		return common.Address{}, fmt.Errorf("%w: signature is nil", ErrInvalidSignature)
	}
	if sig.R == nil || sig.S == nil {
		return common.Address{}, fmt.Errorf("%w: R or S is nil", ErrInvalidSignature)
	}

	rBytes := sig.R.Bytes()
	if len(rBytes) > maxScalarBytes {
		return common.Address{}, fmt.Errorf("%w: R exceeds %d bytes (got %d)", ErrInvalidSignature, maxScalarBytes, len(rBytes))
	}
	sBytes := sig.S.Bytes()
	if len(sBytes) > maxScalarBytes {
		return common.Address{}, fmt.Errorf("%w: S exceeds %d bytes (got %d)", ErrInvalidSignature, maxScalarBytes, len(sBytes))
	}

	sigBytes := make([]byte, 65)
	sig.R.FillBytes(sigBytes[0:32])
	sig.S.FillBytes(sigBytes[32:64])
	sigBytes[64] = sig.YParity

	pubkey, err := crypto.SigToPub(hash.Bytes(), sigBytes)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to recover public key: %w", err)
	}

	return crypto.PubkeyToAddress(*pubkey), nil
}

// VerifySignature checks whether the signature was produced by this Signer.
func (s *Signer) VerifySignature(hash common.Hash, sig *Signature) (bool, error) {
	recoveredAddress, err := RecoverAddress(hash, sig)
	if err != nil {
		return false, err
	}
	return recoveredAddress == s.address, nil
}

// Signature is an ECDSA signature (R, S, YParity).
type Signature struct {
	R       *big.Int `json:"r"`
	S       *big.Int `json:"s"`
	YParity uint8    `json:"yParity"`
}

// V returns the legacy V value (27 or 28).
func (s *Signature) V() uint8 {
	return 27 + s.YParity
}

// SignatureEnvelope is a typed signature wrapper (secp256k1, p256, webauthn, keychain).
type SignatureEnvelope struct {
	Type      string     `json:"type"`
	Signature *Signature `json:"signature"`
	Raw       []byte     `json:"raw"`
}

// NewSignature creates an ECDSA signature.
func NewSignature(r, s *big.Int, yParity uint8) *Signature {
	return &Signature{R: r, S: s, YParity: yParity}
}

// NewSignatureEnvelope creates a secp256k1-typed signature envelope.
func NewSignatureEnvelope(r, s *big.Int, yParity uint8) *SignatureEnvelope {
	return &SignatureEnvelope{
		Type:      "secp256k1",
		Signature: NewSignature(r, s, yParity),
	}
}
