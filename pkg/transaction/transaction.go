package transaction

import (
	"fmt"
	"math/big"

	"github.com/BoyaaLabs/boyaa-core/pkg/signer"
	"github.com/ethereum/go-ethereum/common"
)

// Tx is a Boyaa chain transaction (account abstraction format).
// It serves both as the build/sign/serialize structure and as the target
// for JSON-RPC query results (eth_getTransactionByHash, etc.).
// RPC-context fields are zero-valued when building a new transaction.
type Tx struct {
	// Core fields
	ChainID              *big.Int   `json:"-"`
	MaxPriorityFeePerGas *big.Int   `json:"-"`
	MaxFeePerGas         *big.Int   `json:"-"`
	Gas                  uint64     `json:"-"`
	Calls                []Call     `json:"-"`
	AccessList           AccessList `json:"-"`
	NonceKey             *big.Int   `json:"-"` // 2D nonce sequence key (192-bit)
	Nonce                uint64     `json:"-"` // current sequence value
	ValidBefore          uint64     `json:"-"` // expiry timestamp (optional)
	ValidAfter           uint64     `json:"-"` // active timestamp (optional)

	// Signatures
	Signature         *signer.SignatureEnvelope `json:"-"` // sender signature
	FeePayerSignature *signer.Signature         `json:"-"` // fee payer signature (nil when unsigned)

	// AwaitingFeePayer: when true, serialization uses 0x00 marker for fee payer slot.
	AwaitingFeePayer bool `json:"-"`

	From common.Address `json:"-"` // sender address (recovered from signature)

	// RPC query context (zero-valued when building a new transaction)
	TxHash           common.Hash `json:"-"` // transaction hash
	BlockHash        common.Hash `json:"-"` // block hash
	BlockNumber      *big.Int    `json:"-"` // block number
	TransactionIndex uint64      `json:"-"` // index within block
	TxType           uint64      `json:"-"` // transaction type (e.g. 0x76)
	GasUsed          uint64      `json:"-"` // actual gas consumed (from receipt)
	Status           uint64      `json:"-"` // 1=success 0=failure (from receipt)
}

// Call is a single call in a tx; one tx can have multiple Calls.
type Call struct {
	To    *common.Address `json:"to"`    // target address (nil = contract creation)
	Value *big.Int        `json:"value"` // value in wei
	Data  []byte          `json:"data"`  // calldata
}

// AccessList is EIP-2930 access list.
type AccessList []AccessTuple

// AccessTuple is one entry in the access list.
type AccessTuple struct {
	Address     common.Address `json:"address"`
	StorageKeys []common.Hash  `json:"storageKeys"`
}

// Constants
const (
	SignatureTypeSecp256k1 = "secp256k1" // standard ECDSA
	SignatureTypeP256      = "p256"      // P256
	SignatureTypeWebAuthn  = "webauthn"  // WebAuthn

	ChainIdMainnet  = 266  // Boyaa mainnet
	ChainIdTestnet  = 1434 // Boyaa Test
	RpcUrlMainnet   = "https://rpc.boyaa.xyz"
	RpcUrlTestnet   = "http://localhost:8545" // Boyaa Test RPC; set BOYAA_RPC_URL for real testnet
	DefaultNonceKey = 0                       // default nonce key for sequential txs
)

// Boyaa Test chain display name and token symbol (docs/frontend).
const (
	ChainNameTestnet = "Boyaa Test"
	SymbolBYC        = "BYC"
)

// Boyaa contract addresses; replace with actual deployment as needed.
var (
	NonceManagerAddress = common.HexToAddress("0x4e4F4E4345000000000000000000000000000000") // 2D nonce contract // TODO(boyaa): replace with actual NonceManager
)

// New creates a new tx with Boyaa mainnet defaults.
func New() *Tx {
	return &Tx{
		ChainID:              big.NewInt(ChainIdMainnet),
		MaxPriorityFeePerGas: big.NewInt(0),
		MaxFeePerGas:         big.NewInt(0),
		NonceKey:             big.NewInt(0),
	}
}

// NewDefault creates a new tx with defaults for the given chainID.
func NewDefault(chainID int64) *Tx {
	tx := New()
	tx.ChainID = big.NewInt(chainID)
	tx.NonceKey = big.NewInt(DefaultNonceKey)
	return tx
}

// HasFeePayerSignature returns whether the tx has a fee payer signature.
func (tx *Tx) HasFeePayerSignature() bool {
	return tx.FeePayerSignature != nil
}

// IsExpired returns true if currentTime >= ValidBefore (when ValidBefore is set).
func (tx *Tx) IsExpired(currentTime uint64) bool {
	return tx.ValidBefore > 0 && currentTime >= tx.ValidBefore
}

// IsActive returns true when ValidAfter is not set or currentTime >= ValidAfter.
func (tx *Tx) IsActive(currentTime uint64) bool {
	return tx.ValidAfter == 0 || currentTime >= tx.ValidAfter
}

// String returns a readable representation of the tx.
func (tx *Tx) String() string {
	fromAddr := "not recovered"
	if tx.From != (common.Address{}) {
		fromAddr = tx.From.Hex()
	}

	hasSig := "no"
	if tx.Signature != nil {
		hasSig = "yes"
	}

	hasFeePayerSig := "no"
	if tx.FeePayerSignature != nil {
		hasFeePayerSig = "yes"
	}

	return fmt.Sprintf("Transaction{ChainID: %s, Gas: %d, Calls: %d, From: %s, Signed: %s, FeePayerSigned: %s}",
		tx.ChainID, tx.Gas, len(tx.Calls), fromAddr, hasSig, hasFeePayerSig)
}

// Validate checks the tx is valid before signing or serialization.
func (tx *Tx) Validate() error {
	if tx.ChainID == nil || tx.ChainID.Sign() == 0 {
		return fmt.Errorf("%w: chain ID must be set", ErrInvalidTransaction)
	}

	if tx.Gas == 0 {
		return fmt.Errorf("%w: gas must be greater than 0", ErrInvalidTransaction)
	}

	if len(tx.Calls) == 0 {
		return fmt.Errorf("%w: transaction must have at least one call", ErrInvalidTransaction)
	}

	for i, call := range tx.Calls {
		if call.Value == nil {
			return fmt.Errorf("%w: call %d has nil value", ErrInvalidTransaction, i)
		}
	}

	if tx.NonceKey == nil {
		return fmt.Errorf("%w: nonce key must be set", ErrInvalidTransaction)
	}

	return nil
}

// Hash returns the Keccak256 hash of the fully signed tx (on-chain tx hash).
func (tx *Tx) Hash() (common.Hash, error) {
	if tx.Signature == nil {
		return common.Hash{}, ErrNoSignature
	}

	serialized, err := Serialize(tx, nil)
	if err != nil {
		return common.Hash{}, fmt.Errorf("failed to serialize: %w", err)
	}

	return ComputeHash(serialized)
}

// Clone deep-copies the tx (signatures are not copied).
func (tx *Tx) Clone() *Tx {
	clone := &Tx{
		ChainID:              new(big.Int).Set(tx.ChainID),
		MaxPriorityFeePerGas: new(big.Int).Set(tx.MaxPriorityFeePerGas),
		MaxFeePerGas:         new(big.Int).Set(tx.MaxFeePerGas),
		Gas:                  tx.Gas,
		NonceKey:             new(big.Int).Set(tx.NonceKey),
		Nonce:                tx.Nonce,
		ValidBefore:          tx.ValidBefore,
		ValidAfter:           tx.ValidAfter,
		From:                 tx.From,
		TxHash:               tx.TxHash,
		BlockHash:            tx.BlockHash,
		TransactionIndex:     tx.TransactionIndex,
		TxType:               tx.TxType,
		GasUsed:              tx.GasUsed,
		Status:               tx.Status,
	}
	if tx.BlockNumber != nil {
		clone.BlockNumber = new(big.Int).Set(tx.BlockNumber)
	}

	clone.Calls = make([]Call, len(tx.Calls))
	for i, call := range tx.Calls {
		clone.Calls[i] = Call{
			Value: new(big.Int).Set(call.Value),
			Data:  append([]byte{}, call.Data...),
		}
		if call.To != nil {
			toAddr := *call.To
			clone.Calls[i].To = &toAddr
		}
	}

	clone.AccessList = make(AccessList, len(tx.AccessList))
	for i, entry := range tx.AccessList {
		clone.AccessList[i] = AccessTuple{
			Address:     entry.Address,
			StorageKeys: append([]common.Hash{}, entry.StorageKeys...),
		}
	}

	return clone
}
