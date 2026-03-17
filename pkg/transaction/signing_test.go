// Tests tx signing and verification: SignTransaction, AddFeePayerSignature, VerifySignature/VerifyFeePayerSignature/VerifyDualSignatures,
// and error paths (no sender sig, non-secp256k1 type) for correct sponsorship and dual-sign flow.
package transaction

import (
	"math/big"
	"testing"

	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/BoyaaLabs/boyaa-core/pkg/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

func TestSignTransaction(t *testing.T) {
	key, ok := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	if !ok {
		t.Skip("BOYAA_TEST_SENDER_KEY must be set")
	}
	senderSigner, err := signer.NewSigner(key)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(1000000),
		MaxFeePerGas:         big.NewInt(2000000),
		Gas:                  21000,
		Calls: []Call{
			{
				To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
				Value: big.NewInt(1000000),
				Data:  []byte{},
			},
		},
		AccessList:        AccessList{},
		NonceKey:          big.NewInt(0),
		Nonce:             1,
		Signature:         nil,
		FeePayerSignature: nil,
	}

	err = SignTransaction(tx, senderSigner)
	assert.NoError(t, err)

	assert.NotNil(t, tx.Signature, "SignTransaction() did not add signature")
	assert.Equal(t, SignatureTypeSecp256k1, tx.Signature.Type)
	assert.NotNil(t, tx.Signature.Signature.R, "SignTransaction() signature has nil R")
	assert.NotNil(t, tx.Signature.Signature.S, "SignTransaction() signature has nil S")
	assert.Equal(t, senderSigner.Address(), tx.From)
}

func TestAddFeePayerSignature(t *testing.T) {
	sk, ok1 := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	fpk, ok2 := testutil.GetTestKey("BOYAA_TEST_FEE_PAYER_KEY")
	if !ok1 || !ok2 {
		t.Skip("BOYAA_TEST_SENDER_KEY and BOYAA_TEST_FEE_PAYER_KEY must be set")
	}
	senderSigner, err := signer.NewSigner(sk)
	assert.NoError(t, err)
	feePayerSigner, err := signer.NewSigner(fpk)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(1000000),
		MaxFeePerGas:         big.NewInt(2000000),
		Gas:                  21000,
		Calls: []Call{
			{
				To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
				Value: big.NewInt(1000000),
				Data:  []byte{},
			},
		},
		AccessList:        AccessList{},
		NonceKey:          big.NewInt(0),
		Nonce:             1,
		Signature:         nil,
		FeePayerSignature: nil,
		AwaitingFeePayer:  true,
	}

	err = SignTransaction(tx, senderSigner)
	assert.NoError(t, err)

	err = AddFeePayerSignature(tx, feePayerSigner)
	assert.NoError(t, err)

	assert.NotNil(t, tx.FeePayerSignature, "AddFeePayerSignature() did not add fee payer signature")
	assert.NotNil(t, tx.FeePayerSignature.R, "AddFeePayerSignature() signature has nil R")
	assert.NotNil(t, tx.FeePayerSignature.S, "AddFeePayerSignature() signature has nil S")
}

func TestAddFeePayerSignature_NoSenderSignature(t *testing.T) {
	fpk, ok := testutil.GetTestKey("BOYAA_TEST_FEE_PAYER_KEY")
	if !ok {
		t.Skip("BOYAA_TEST_FEE_PAYER_KEY must be set")
	}
	feePayerSigner, err := signer.NewSigner(fpk)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:           big.NewInt(ChainIdMainnet),
		Calls:             []Call{},
		Signature:         nil,
		FeePayerSignature: nil,
	}

	err = AddFeePayerSignature(tx, feePayerSigner)
	assert.Error(t, err, "AddFeePayerSignature() should fail when transaction has no sender signature")
}

func TestVerifySignature(t *testing.T) {
	key, ok := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	if !ok {
		t.Skip("BOYAA_TEST_SENDER_KEY must be set")
	}
	senderSigner, err := signer.NewSigner(key)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(1000000),
		MaxFeePerGas:         big.NewInt(2000000),
		Gas:                  21000,
		Calls: []Call{
			{
				To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
				Value: big.NewInt(1000000),
				Data:  []byte{},
			},
		},
		AccessList:        AccessList{},
		NonceKey:          big.NewInt(0),
		Nonce:             1,
		Signature:         nil,
		FeePayerSignature: nil,
	}

	err = SignTransaction(tx, senderSigner)
	assert.NoError(t, err)

	recoveredSender, err := VerifySignature(tx)
	assert.NoError(t, err)
	assert.Equal(t, senderSigner.Address(), recoveredSender)
}

func TestVerifyFeePayerSignature(t *testing.T) {
	sk, ok1 := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	fpk, ok2 := testutil.GetTestKey("BOYAA_TEST_FEE_PAYER_KEY")
	if !ok1 || !ok2 {
		t.Skip("BOYAA_TEST_SENDER_KEY and BOYAA_TEST_FEE_PAYER_KEY must be set")
	}
	senderSigner, err := signer.NewSigner(sk)
	assert.NoError(t, err)
	feePayerSigner, err := signer.NewSigner(fpk)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(1000000),
		MaxFeePerGas:         big.NewInt(2000000),
		Gas:                  21000,
		Calls: []Call{
			{
				To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
				Value: big.NewInt(1000000),
				Data:  []byte{},
			},
		},
		AccessList:        AccessList{},
		NonceKey:          big.NewInt(0),
		Nonce:             1,
		Signature:         nil,
		FeePayerSignature: nil,
		AwaitingFeePayer:  true,
	}

	err = SignTransaction(tx, senderSigner)
	assert.NoError(t, err)

	err = AddFeePayerSignature(tx, feePayerSigner)
	assert.NoError(t, err)

	recoveredFeePayer, err := VerifyFeePayerSignature(tx, senderSigner.Address())
	assert.NoError(t, err)
	assert.Equal(t, feePayerSigner.Address(), recoveredFeePayer)
}

func TestVerifyDualSignatures(t *testing.T) {
	sk, ok1 := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	fpk, ok2 := testutil.GetTestKey("BOYAA_TEST_FEE_PAYER_KEY")
	if !ok1 || !ok2 {
		t.Skip("BOYAA_TEST_SENDER_KEY and BOYAA_TEST_FEE_PAYER_KEY must be set")
	}
	senderSigner, err := signer.NewSigner(sk)
	assert.NoError(t, err)
	feePayerSigner, err := signer.NewSigner(fpk)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(1000000),
		MaxFeePerGas:         big.NewInt(2000000),
		Gas:                  21000,
		Calls: []Call{
			{
				To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
				Value: big.NewInt(1000000),
				Data:  []byte{},
			},
		},
		AccessList:        AccessList{},
		NonceKey:          big.NewInt(0),
		Nonce:             1,
		Signature:         nil,
		FeePayerSignature: nil,
		AwaitingFeePayer:  true,
	}

	err = SignTransaction(tx, senderSigner)
	assert.NoError(t, err)

	err = AddFeePayerSignature(tx, feePayerSigner)
	assert.NoError(t, err)

	recoveredSender, recoveredFeePayer, err := VerifyDualSignatures(tx)
	assert.NoError(t, err)
	assert.Equal(t, senderSigner.Address(), recoveredSender)
	assert.Equal(t, feePayerSigner.Address(), recoveredFeePayer)
}

func TestSignAndRoundtrip(t *testing.T) {
	sk, ok1 := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	fpk, ok2 := testutil.GetTestKey("BOYAA_TEST_FEE_PAYER_KEY")
	if !ok1 || !ok2 {
		t.Skip("BOYAA_TEST_SENDER_KEY and BOYAA_TEST_FEE_PAYER_KEY must be set")
	}
	senderSigner, err := signer.NewSigner(sk)
	assert.NoError(t, err)
	feePayerSigner, err := signer.NewSigner(fpk)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(1000000),
		MaxFeePerGas:         big.NewInt(2000000),
		Gas:                  21000,
		Calls: []Call{
			{
				To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
				Value: big.NewInt(1000000),
				Data:  []byte{0xde, 0xad, 0xbe, 0xef},
			},
		},
		AccessList:        AccessList{},
		NonceKey:          big.NewInt(0),
		Nonce:             1,
		Signature:         nil,
		FeePayerSignature: nil,
		AwaitingFeePayer:  true,
	}

	err = SignTransaction(tx, senderSigner)
	assert.NoError(t, err)

	err = AddFeePayerSignature(tx, feePayerSigner)
	assert.NoError(t, err)

	serialized, err := Serialize(tx, nil)
	assert.NoError(t, err)

	deserialized, err := Deserialize(serialized)
	assert.NoError(t, err)

	recoveredSender, recoveredFeePayer, err := VerifyDualSignatures(deserialized)
	assert.NoError(t, err)
	assert.Equal(t, senderSigner.Address(), recoveredSender, "After roundtrip: sender mismatch")
	assert.Equal(t, feePayerSigner.Address(), recoveredFeePayer, "After roundtrip: feePayer mismatch")
}

func TestVerifySignature_AfterFeePayerSigns(t *testing.T) {
	sk, ok1 := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	fpk, ok2 := testutil.GetTestKey("BOYAA_TEST_FEE_PAYER_KEY")
	if !ok1 || !ok2 {
		t.Skip("BOYAA_TEST_SENDER_KEY and BOYAA_TEST_FEE_PAYER_KEY must be set")
	}
	senderSigner, err := signer.NewSigner(sk)
	assert.NoError(t, err)
	feePayerSigner, err := signer.NewSigner(fpk)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(1000000),
		MaxFeePerGas:         big.NewInt(2000000),
		Gas:                  21000,
		Calls: []Call{
			{
				To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
				Value: big.NewInt(1000000),
				Data:  []byte{},
			},
		},
		AccessList:       AccessList{},
		NonceKey:         big.NewInt(0),
		Nonce:            1,
		AwaitingFeePayer: true,
	}

	err = SignTransaction(tx, senderSigner)
	assert.NoError(t, err)

	recoveredBeforeFeePayer, err := VerifySignature(tx)
	assert.NoError(t, err)
	assert.Equal(t, senderSigner.Address(), recoveredBeforeFeePayer)

	err = AddFeePayerSignature(tx, feePayerSigner)
	assert.NoError(t, err)

	recoveredAfterFeePayer, err := VerifySignature(tx)
	assert.NoError(t, err)
	assert.Equal(t, senderSigner.Address(), recoveredAfterFeePayer,
		"Sender signature should remain valid after fee payer signs")
}

func TestVerifySignature_UnsupportedType(t *testing.T) {
	tests := []struct {
		name    string
		sigType string
	}{
		{"p256", SignatureTypeP256},
		{"webauthn", SignatureTypeWebAuthn},
		{"keychain", "keychain"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := &Tx{
				ChainID:  big.NewInt(ChainIdMainnet),
				Gas:      21000,
				NonceKey: big.NewInt(0),
				Calls: []Call{
					{
						To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
						Value: big.NewInt(0),
						Data:  []byte{},
					},
				},
				Signature: &signer.SignatureEnvelope{
					Type:      tt.sigType,
					Signature: signer.NewSignature(big.NewInt(123), big.NewInt(456), 0),
				},
			}

			_, err := VerifySignature(tx)
			assert.Error(t, err)
			assert.ErrorIs(t, err, ErrUnsupportedSignatureType)
		})
	}
}

func TestVerifySignature_Secp256k1TypeValid(t *testing.T) {
	key, ok := testutil.GetTestKey("BOYAA_TEST_SENDER_KEY")
	if !ok {
		t.Skip("BOYAA_TEST_SENDER_KEY must be set")
	}
	senderSigner, err := signer.NewSigner(key)
	assert.NoError(t, err)

	tx := &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(1000000),
		MaxFeePerGas:         big.NewInt(2000000),
		Gas:                  21000,
		Calls: []Call{
			{
				To:    addrPtr(common.HexToAddress("0x1234567890123456789012345678901234567890")),
				Value: big.NewInt(1000000),
				Data:  []byte{},
			},
		},
		NonceKey: big.NewInt(0),
		Nonce:    1,
	}

	err = SignTransaction(tx, senderSigner)
	assert.NoError(t, err)
	assert.Equal(t, SignatureTypeSecp256k1, tx.Signature.Type)

	recovered, err := VerifySignature(tx)
	assert.NoError(t, err)
	assert.Equal(t, senderSigner.Address(), recovered)

	tx.Signature.Type = ""
	recovered, err = VerifySignature(tx)
	assert.NoError(t, err)
	assert.Equal(t, senderSigner.Address(), recovered)
}
