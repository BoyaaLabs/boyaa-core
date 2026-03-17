package keychain

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

const GetRemainingLimitSelector = "0x63b4290d"

func byteSliceToBigInt(b []byte) *big.Int {
	return new(big.Int).SetBytes(b)
}

// EncodeGetRemainingLimitCalldata encodes calldata for getRemainingLimit(address,address,address).
func EncodeGetRemainingLimitCalldata(accountAddress, keyID, tokenAddress common.Address) string {
	accountPadded := padAddress(accountAddress)
	keyPadded := padAddress(keyID)
	tokenPadded := padAddress(tokenAddress)
	return GetRemainingLimitSelector + accountPadded + keyPadded + tokenPadded
}

func padAddress(addr common.Address) string {
	return strings.Repeat("0", 24) + strings.ToLower(hex.EncodeToString(addr.Bytes()))
}

// ParseRemainingLimitResult parses getRemainingLimit return (32-byte uint256).
func ParseRemainingLimitResult(result []byte) *big.Int {
	if len(result) == 0 {
		return big.NewInt(0)
	}
	return new(big.Int).SetBytes(result)
}

// IsKeychainSignature returns true if the bytes are a Keychain signature.
func IsKeychainSignature(sig []byte) bool {
	return len(sig) == KeychainSignatureLength && sig[0] == KeychainSignatureType
}

// GetKeychainAddress returns the AccountKeychain precompile address.
func GetKeychainAddress() common.Address {
	return common.HexToAddress(AccountKeychainAddress)
}

const (
	AuthorizeKeySelector        = "0x54063a55"
	RevokeKeySelector           = "0x5ae7ab32"
	UpdateSpendingLimitSelector = "0xcbbb4480"
	GetKeySelector              = "0xbc298553"
	GetTransactionKeySelector   = "0xb07fbc1a"
)

// SpendingLimit is the spending limit for a token.
type SpendingLimit struct {
	Token  common.Address
	Amount *big.Int
}

// AuthorizedKey is an authorized access key and its config.
type AuthorizedKey struct {
	KeyID         common.Address
	SignatureType uint8
	Expiry        uint64
	EnforceLimits bool
	IsRevoked     bool
}

// ValidateAccessKeySignature checks that the signature is a valid Keychain signature.
func ValidateAccessKeySignature(sig []byte) error {
	if len(sig) != KeychainSignatureLength {
		return fmt.Errorf("invalid signature length: expected %d, got %d", KeychainSignatureLength, len(sig))
	}
	if sig[0] != KeychainSignatureType {
		return fmt.Errorf("invalid signature type: expected 0x%02x, got 0x%02x", KeychainSignatureType, sig[0])
	}
	return nil
}
