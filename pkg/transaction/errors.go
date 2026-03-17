package transaction

import "errors"

// Sentinel errors for common cases; use errors.Is to check.
var (
	ErrNoSignature              = errors.New("transaction has no signature")
	ErrNoFeePayerSignature      = errors.New("transaction has no fee payer signature")
	ErrMissingSenderSignature   = errors.New("transaction must have sender signature before adding fee payer signature")
	ErrInvalidTransaction       = errors.New("invalid transaction")
	ErrInvalidTransactionType   = errors.New("invalid transaction type")
	ErrUnsupportedSignatureType = errors.New("unsupported signature type for verification")
	ErrInvalidSignatureType     = errors.New("invalid signature type")
)
