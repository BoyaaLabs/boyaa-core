// Tests signer creation, signing, address recovery, and invalid signature handling:
// create Signer from hex key, sign hash/raw data, RecoverAddress and VerifySignature, and error paths (oversized R/S, nil).
package signer

import (
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/BoyaaLabs/boyaa-core/pkg/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
)

func TestNewSigner(t *testing.T) {
	key1, ok1 := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	key2, ok2 := testutil.GetTestKey("BOYAA_TEST_OTHER_KEY")
	if !ok1 || !ok2 {
		t.Skip("BOYAA_TEST_SENDER_KEY and BOYAA_TEST_OTHER_KEY must be set for signer tests")
	}
	wantAddr1 := ""
	{
		s, err := NewSigner(key1)
		if err != nil {
			t.Fatal(err)
		}
		wantAddr1 = s.Address().Hex()
	}
	wantAddr2 := ""
	{
		s, err := NewSigner(key2)
		if err != nil {
			t.Fatal(err)
		}
		wantAddr2 = s.Address().Hex()
	}

	tests := []struct {
		name       string
		privateKey string
		wantErr    bool
		wantAddr   string
	}{
		{"valid key with 0x prefix", key1, false, wantAddr1},
		{"valid key without 0x prefix", strings.TrimPrefix(key1, "0x"), false, wantAddr1},
		{"different key", key2, false, wantAddr2},
		{"invalid hex", "0xzzz", true, ""},
		{"empty string", "", true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewSigner(tt.privateKey)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantAddr, got.Address().Hex())
		})
	}
}

func TestSigner_Sign(t *testing.T) {
	key, ok := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	if !ok {
		t.Skip("BOYAA_TEST_SENDER_KEY must be set")
	}
	sgn, err := NewSigner(key)
	assert.NoError(t, err)

	testHash := crypto.Keccak256Hash([]byte("test message"))

	sig, err := sgn.Sign(testHash)
	assert.NoError(t, err)
	assert.NotNil(t, sig.R)
	assert.NotNil(t, sig.S)
	assert.LessOrEqual(t, sig.YParity, uint8(1))

	expectedV := uint8(27 + sig.YParity)
	assert.Equal(t, expectedV, sig.V())
}

func TestSigner_SignData(t *testing.T) {
	key, ok := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	if !ok {
		t.Skip("BOYAA_TEST_SENDER_KEY must be set")
	}
	sgn, err := NewSigner(key)
	assert.NoError(t, err)

	testData := []byte("test message")

	sig, err := sgn.SignData(testData)
	assert.NoError(t, err)
	assert.NotNil(t, sig.R)
	assert.NotNil(t, sig.S)

	testHash := crypto.Keccak256Hash(testData)
	sig2, err := sgn.Sign(testHash)
	assert.NoError(t, err)

	assert.Equal(t, 0, sig.R.Cmp(sig2.R))
	assert.Equal(t, 0, sig.S.Cmp(sig2.S))
	assert.Equal(t, sig.YParity, sig2.YParity)
}

func TestRecoverAddress(t *testing.T) {
	key, ok := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	if !ok {
		t.Skip("BOYAA_TEST_SENDER_KEY must be set")
	}
	sgn, err := NewSigner(key)
	assert.NoError(t, err)

	testHash := crypto.Keccak256Hash([]byte("test message"))

	sig, err := sgn.Sign(testHash)
	assert.NoError(t, err)

	recoveredAddr, err := RecoverAddress(testHash, sig)
	assert.NoError(t, err)

	assert.Equal(t, sgn.Address(), recoveredAddr)
}

func TestRecoverAddress_InvalidSignatures(t *testing.T) {
	big33Bytes := new(big.Int).Lsh(big.NewInt(1), 256)

	tests := []struct {
		name       string
		sig        *Signature
		wantErr    bool
		wantErrStr string
	}{
		{
			name:       "nil signature",
			sig:        nil,
			wantErr:    true,
			wantErrStr: "signature is nil",
		},
		{
			name:       "nil R",
			sig:        &Signature{R: nil, S: big.NewInt(1), YParity: 0},
			wantErr:    true,
			wantErrStr: "nil",
		},
		{
			name:       "nil S",
			sig:        &Signature{R: big.NewInt(1), S: nil, YParity: 0},
			wantErr:    true,
			wantErrStr: "nil",
		},
		{
			name:       "nil R and S",
			sig:        &Signature{R: nil, S: nil, YParity: 0},
			wantErr:    true,
			wantErrStr: "nil",
		},
		{
			name:       "oversized R (33 bytes)",
			sig:        &Signature{R: big33Bytes, S: big.NewInt(1), YParity: 0},
			wantErr:    true,
			wantErrStr: "R exceeds",
		},
		{
			name:       "oversized S (33 bytes)",
			sig:        &Signature{R: big.NewInt(1), S: big33Bytes, YParity: 0},
			wantErr:    true,
			wantErrStr: "S exceeds",
		},
		{
			name:       "oversized R and S",
			sig:        &Signature{R: big33Bytes, S: big33Bytes, YParity: 0},
			wantErr:    true,
			wantErrStr: "R exceeds",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RecoverAddress(common.Hash{}, tt.sig)
			if tt.wantErr {
				assert.Error(t, err)
				assert.True(t, errors.Is(err, ErrInvalidSignature))
				assert.Contains(t, err.Error(), tt.wantErrStr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestVerifySignature(t *testing.T) {
	key, ok := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	if !ok {
		t.Skip("BOYAA_TEST_SENDER_KEY must be set")
	}
	sgn, err := NewSigner(key)
	assert.NoError(t, err)

	testHash := crypto.Keccak256Hash([]byte("test message"))
	sig, err := sgn.Sign(testHash)
	assert.NoError(t, err)

	var valid bool
	valid, err = sgn.VerifySignature(testHash, sig)
	assert.NoError(t, err)
	assert.True(t, valid)

	otherSig := &Signature{R: big.NewInt(1), S: big.NewInt(2), YParity: 0}
	valid, err = sgn.VerifySignature(testHash, otherSig)
	assert.NoError(t, err)
	assert.False(t, valid)
}
