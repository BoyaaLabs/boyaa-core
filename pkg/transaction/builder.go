package transaction

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// Builder provides a fluent API to build a transaction.
type Builder struct {
	tx *Tx
}

// NewBuilder creates a transaction builder (default Boyaa mainnet).
func NewBuilder(chainID ...*big.Int) *Builder {
	cid := big.NewInt(ChainIdMainnet)
	if len(chainID) > 0 && chainID[0] != nil {
		cid = chainID[0]
	}
	return &Builder{
		tx: &Tx{
			ChainID:              cid,
			MaxPriorityFeePerGas: big.NewInt(0),
			MaxFeePerGas:         big.NewInt(0),
			NonceKey:             big.NewInt(DefaultNonceKey),
		},
	}
}

// SetGas sets the gas limit.
func (b *Builder) SetGas(gas uint64) *Builder {
	b.tx.Gas = gas
	return b
}

// SetMaxFeePerGas sets max fee per gas.
func (b *Builder) SetMaxFeePerGas(maxFee *big.Int) *Builder {
	b.tx.MaxFeePerGas = maxFee
	return b
}

// SetMaxPriorityFeePerGas sets max priority fee per gas.
func (b *Builder) SetMaxPriorityFeePerGas(maxPriorityFee *big.Int) *Builder {
	b.tx.MaxPriorityFeePerGas = maxPriorityFee
	return b
}

// SetNonce sets nonce (use with SetNonceKey for 2D nonce).
func (b *Builder) SetNonce(nonce uint64) *Builder {
	b.tx.Nonce = nonce
	return b
}

// SetNonceKey sets the 2D nonce sequence key.
func (b *Builder) SetNonceKey(nonceKey *big.Int) *Builder {
	b.tx.NonceKey = nonceKey
	return b
}

// SetValidBefore sets expiry timestamp.
func (b *Builder) SetValidBefore(validBefore uint64) *Builder {
	b.tx.ValidBefore = validBefore
	return b
}

// SetValidAfter sets active timestamp.
func (b *Builder) SetValidAfter(validAfter uint64) *Builder {
	b.tx.ValidAfter = validAfter
	return b
}

// AddCall adds one call to the transaction.
func (b *Builder) AddCall(to common.Address, value *big.Int, data []byte) *Builder {
	if value == nil {
		value = big.NewInt(0)
	}
	if data == nil {
		data = []byte{}
	}
	b.tx.Calls = append(b.tx.Calls, Call{
		To:    &to,
		Value: value,
		Data:  data,
	})
	return b
}

// AddContractCreation adds a contract creation call.
func (b *Builder) AddContractCreation(value *big.Int, data []byte) *Builder {
	if value == nil {
		value = big.NewInt(0)
	}
	if data == nil {
		data = []byte{}
	}
	b.tx.Calls = append(b.tx.Calls, Call{
		To:    nil,
		Value: value,
		Data:  data,
	})
	return b
}

// AddAccessListEntry adds one entry to the access list.
func (b *Builder) AddAccessListEntry(address common.Address, storageKeys []common.Hash) *Builder {
	b.tx.AccessList = append(b.tx.AccessList, AccessTuple{
		Address:     address,
		StorageKeys: storageKeys,
	})
	return b
}

// SetSponsored marks the tx as awaiting fee payer signature; must be called before SignTransaction.
func (b *Builder) SetSponsored(sponsored bool) *Builder {
	b.tx.AwaitingFeePayer = sponsored
	return b
}

// Build returns the built transaction.
func (b *Builder) Build() *Tx {
	return b.tx
}

// BuildAndValidate builds and validates, then returns the tx.
func (b *Builder) BuildAndValidate() (*Tx, error) {
	if err := b.tx.Validate(); err != nil {
		return nil, err
	}
	return b.tx, nil
}
