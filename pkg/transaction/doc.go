// Package transaction provides Boyaa chain transaction types and helpers.
//
// Transactions use account abstraction format with:
//   - Batched calls: multiple contract calls in one tx
//   - 2D nonce: multi-channel parallel txs via nonceKey
//   - Fee payer mode: third party pays gas (gas sponsorship)
//   - Time window: validAfter / validBefore
//
// # Basic usage
//
//	tx := transaction.New()
//	tx.Gas = 100000
//	tx.Calls = []transaction.Call{{To: &addr, Value: big.NewInt(0), Data: data}}
//	signer, _ := signer.NewSigner("0x...")
//	transaction.SignTransaction(tx, signer)
//	serialized, _ := transaction.Serialize(tx, nil)
//
// # Fee payer (gas sponsorship)
//
//	transaction.SignTransaction(userTx, userSigner)
//	transaction.AddFeePayerSignature(userTx, feePayerSigner)
//	serialized, _ := transaction.Serialize(userTx, nil)
//
// # 2D Nonce
//
//	tx1.NonceKey = big.NewInt(1)
//	tx1.Nonce = 0
//	tx2.NonceKey = big.NewInt(2)
//	tx2.Nonce = 0  // parallel channel
package transaction
