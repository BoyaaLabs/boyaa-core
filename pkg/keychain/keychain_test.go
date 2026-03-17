// Tests Keychain V2: BuildKeychainSignature/ParseKeychainSignature roundtrip, SignWithAccessKey for tx,
// VerifyAccessKeySignature recovering root account and access key address, and helpers like IsKeychainSignature,
// ValidateAccessKeySignature, EncodeGetRemainingLimitCalldata.
package keychain

import (
	"math/big"
	"testing"

	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/BoyaaLabs/boyaa-core/pkg/transaction"
	"github.com/BoyaaLabs/boyaa-core/pkg/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

func TestBuildKeychainSignature(t *testing.T) {
	r := new(big.Int)
	r.SetString("12345678901234567890123456789012345678901234567890", 10)
	s := new(big.Int)
	s.SetString("98765432109876543210987654321098765432109876543210", 10)
	yParity := uint8(0)

	innerSig := signer.NewSignature(r, s, yParity)
	rootAccount := common.HexToAddress("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")

	keychainSig := BuildKeychainSignature(innerSig, rootAccount)

	assert.Len(t, keychainSig, KeychainSignatureLength, "expected length %d, got %d", KeychainSignatureLength, len(keychainSig))
	assert.Equal(t, byte(KeychainSignatureType), keychainSig[0], "expected type 0x%02x, got 0x%02x", KeychainSignatureType, keychainSig[0])

	recoveredRoot := common.BytesToAddress(keychainSig[1:21])
	assert.Equal(t, rootAccount, recoveredRoot, "root account mismatch")
	assert.Equal(t, yParity, keychainSig[85], "yParity mismatch")
}

func TestParseKeychainSignature(t *testing.T) {
	r := new(big.Int)
	r.SetString("12345678901234567890123456789012345678901234567890", 10)
	s := new(big.Int)
	s.SetString("98765432109876543210987654321098765432109876543210", 10)
	yParity := uint8(1)

	innerSig := signer.NewSignature(r, s, yParity)
	rootAccount := common.HexToAddress("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")

	keychainSig := BuildKeychainSignature(innerSig, rootAccount)

	sigType, parsedRoot, parsedInner, err := ParseKeychainSignature(keychainSig)
	assert.NoError(t, err)
	assert.Equal(t, byte(KeychainSignatureType), sigType)
	assert.Equal(t, rootAccount, parsedRoot)
	assert.Equal(t, 0, parsedInner.R.Cmp(r))
	assert.Equal(t, 0, parsedInner.S.Cmp(s))
	assert.Equal(t, yParity, parsedInner.YParity)
}

func TestParseKeychainSignature_InvalidLength(t *testing.T) {
	_, _, _, err := ParseKeychainSignature([]byte{0x04, 0x01, 0x02})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid keychain signature length")
}

func TestParseKeychainSignature_InvalidType(t *testing.T) {
	sig := make([]byte, KeychainSignatureLength)
	sig[0] = 0x01

	_, _, _, err := ParseKeychainSignature(sig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid keychain signature type")
}

func TestSignWithAccessKey(t *testing.T) {
	rootKey, ok1 := testutil.GetTestKey("BOYAA_TEST_ROOT_KEY")
	accessKey, ok2 := testutil.GetTestKey("BOYAA_TEST_ACCESS_KEY")
	if !ok1 || !ok2 {
		t.Skip("BOYAA_TEST_ROOT_KEY and BOYAA_TEST_ACCESS_KEY must be set")
	}
	rootSigner, err := signer.NewSigner(rootKey)
	assert.NoError(t, err)
	accessKeySigner, err := signer.NewSigner(accessKey)
	assert.NoError(t, err)

	rootAccount := rootSigner.Address()

	recipient := common.HexToAddress("0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC")
	tx := transaction.New()
	tx.ChainID = big.NewInt(transaction.ChainIdMainnet)
	tx.Gas = 21000
	tx.MaxFeePerGas = big.NewInt(1000000000)
	tx.MaxPriorityFeePerGas = big.NewInt(1000000000)
	tx.NonceKey = big.NewInt(0)
	tx.Nonce = 1
	tx.Calls = []transaction.Call{
		{To: &recipient, Value: big.NewInt(1000000), Data: []byte{}},
	}

	err = SignWithAccessKey(tx, accessKeySigner, rootAccount)
	assert.NoError(t, err)

	assert.NotNil(t, tx.Signature, "signature is nil")
	assert.Equal(t, "keychain", tx.Signature.Type, "expected signature type 'keychain', got '%s'", tx.Signature.Type)
	assert.NotNil(t, tx.Signature.Raw, "raw signature is nil")
	assert.Len(t, tx.Signature.Raw, KeychainSignatureLength, "expected raw signature length %d, got %d", KeychainSignatureLength, len(tx.Signature.Raw))
	assert.Equal(t, rootAccount, tx.From, "expected from %s, got %s", rootAccount.Hex(), tx.From.Hex())
}

func TestVerifyAccessKeySignature(t *testing.T) {
	rootKey, ok1 := testutil.GetTestKey("BOYAA_TEST_ROOT_KEY")
	accessKey, ok2 := testutil.GetTestKey("BOYAA_TEST_ACCESS_KEY")
	if !ok1 || !ok2 {
		t.Skip("BOYAA_TEST_ROOT_KEY and BOYAA_TEST_ACCESS_KEY must be set")
	}
	rootSigner, err := signer.NewSigner(rootKey)
	assert.NoError(t, err)
	accessKeySigner, err := signer.NewSigner(accessKey)
	assert.NoError(t, err)

	rootAccount := rootSigner.Address()
	expectedAccessKeyAddr := accessKeySigner.Address()

	recipient := common.HexToAddress("0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC")
	tx := transaction.New()
	tx.ChainID = big.NewInt(transaction.ChainIdMainnet)
	tx.Gas = 21000
	tx.MaxFeePerGas = big.NewInt(1000000000)
	tx.MaxPriorityFeePerGas = big.NewInt(1000000000)
	tx.NonceKey = big.NewInt(0)
	tx.Nonce = 1
	tx.Calls = []transaction.Call{
		{To: &recipient, Value: big.NewInt(1000000), Data: []byte{}},
	}

	err = SignWithAccessKey(tx, accessKeySigner, rootAccount)
	assert.NoError(t, err)

	accessKeyAddr, recoveredRoot, err := VerifyAccessKeySignature(tx)
	assert.NoError(t, err)
	assert.Equal(t, expectedAccessKeyAddr, accessKeyAddr, "access key address mismatch")
	assert.Equal(t, rootAccount, recoveredRoot, "root account mismatch")
}

func TestIsKeychainSignature(t *testing.T) {
	validSig := make([]byte, KeychainSignatureLength)
	validSig[0] = KeychainSignatureType
	assert.True(t, IsKeychainSignature(validSig), "expected true for valid keychain signature")

	wrongType := make([]byte, KeychainSignatureLength)
	wrongType[0] = 0x01
	assert.False(t, IsKeychainSignature(wrongType), "expected false for wrong type")

	wrongLength := make([]byte, 65)
	wrongLength[0] = KeychainSignatureType
	assert.False(t, IsKeychainSignature(wrongLength), "expected false for wrong length")
}

func TestGetKeychainAddress(t *testing.T) {
	addr := GetKeychainAddress()
	expected := common.HexToAddress(AccountKeychainAddress)
	assert.Equal(t, expected, addr, "expected %s, got %s", expected.Hex(), addr.Hex())
}

func TestEncodeGetRemainingLimitCalldata(t *testing.T) {
	account := common.HexToAddress("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	keyID := common.HexToAddress("0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC")
	token := common.HexToAddress("0x90F79bf6EB2c4f870365E785982E1f101E93b906")

	calldata := EncodeGetRemainingLimitCalldata(account, keyID, token)

	assert.Equal(t, GetRemainingLimitSelector, calldata[:10], "expected selector %s, got %s", GetRemainingLimitSelector, calldata[:10])
	expectedLen := 10 + 64*3
	assert.Len(t, calldata, expectedLen, "expected length %d, got %d", expectedLen, len(calldata))
}

func TestValidateAccessKeySignature(t *testing.T) {
	valid := make([]byte, KeychainSignatureLength)
	valid[0] = KeychainSignatureType
	err := ValidateAccessKeySignature(valid)
	assert.NoError(t, err)

	err = ValidateAccessKeySignature([]byte{0x04})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid signature length")

	invalid := make([]byte, KeychainSignatureLength)
	invalid[0] = 0x01
	err = ValidateAccessKeySignature(invalid)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid signature type")
}
