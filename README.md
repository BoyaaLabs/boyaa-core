# boyaa-core

Go SDK for Boyaa Chain — build, sign, serialize, and send transactions.

## Features

- **2D nonce**: Use `NonceKey` and `client.GetNonce(ctx, address, nonceKey)` to send transactions in parallel over multiple channels without blocking on a single nonce queue.
- **Gas sponsorship (fee payer)**: User signs first; a fee payer adds a second signature; the dual-signed transaction is then broadcast. Builder supports `SetSponsored(true)`.
- **Keychain V2**: Access-key signing (`keychain.SignWithAccessKey`), signature parsing, verification, and on-chain key management helpers (authorize, revoke, spending limits).
- **Account abstraction tx format**: Multiple calls per tx, AccessList, `validAfter` / `validBefore` time windows, contract creation. Serialization uses prefix `0x76` (normal) or `0x78` (fee payer signing).
- **Batch RPC**: Send multiple JSON-RPC requests in a single HTTP call via `client.SendBatch`.

## Installation

```bash
go get github.com/BoyaaLabs/boyaa-core
```

Requires **Go 1.24+**.

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "math/big"

    "github.com/ethereum/go-ethereum/common"
    "github.com/BoyaaLabs/boyaa-core/pkg/client"
    "github.com/BoyaaLabs/boyaa-core/pkg/signer"
    "github.com/BoyaaLabs/boyaa-core/pkg/transaction"
)

func main() {
    c := client.New(transaction.RpcUrlMainnet)
    s, _ := signer.NewSigner("0x...")
    ctx := context.Background()

    nonce, _ := c.GetTransactionCount(ctx, s.Address().Hex())
    tx := transaction.NewBuilder(big.NewInt(transaction.ChainIdMainnet)).
        SetNonce(nonce).
        SetGas(100_000).
        SetMaxFeePerGas(big.NewInt(2_000_000_000)).
        SetMaxPriorityFeePerGas(big.NewInt(1_000_000_000)).
        AddCall(common.HexToAddress("0x..."), big.NewInt(0), nil).
        Build()

    _ = transaction.SignTransaction(tx, s)
    raw, _ := transaction.Serialize(tx, nil)
    hash, _ := c.SendRawTransaction(ctx, raw)
    fmt.Println("tx hash:", hash)
}
```

## 2D nonce

Use different `NonceKey` values as parallel channels. Query each channel's nonce independently via `client.GetNonce`:

```go
nonce1, _ := c.GetNonce(ctx, s.Address().Hex(), big.NewInt(1))
tx1 := transaction.NewBuilder(big.NewInt(transaction.ChainIdMainnet)).
    SetNonceKey(big.NewInt(1)).
    SetNonce(nonce1).
    SetGas(100_000).
    AddCall(recipient, big.NewInt(0), nil).
    Build()

nonce2, _ := c.GetNonce(ctx, s.Address().Hex(), big.NewInt(2))
tx2 := transaction.NewBuilder(big.NewInt(transaction.ChainIdMainnet)).
    SetNonceKey(big.NewInt(2)).
    SetNonce(nonce2).
    SetGas(100_000).
    AddCall(recipient, big.NewInt(0), nil).
    Build()

// tx1 and tx2 can be signed and sent concurrently
```

See [examples/parallel-nonces](examples/parallel-nonces) for a full example.

## Gas sponsorship (fee payer)

1. User builds a sponsored transaction (`SetSponsored(true)`) and signs it.
2. Fee payer adds a second signature: `transaction.AddFeePayerSignature(tx, feePayerSigner)`.
3. Serialize and broadcast the dual-signed transaction.

```go
tx := transaction.NewBuilder(big.NewInt(chainID)).
    SetSponsored(true).
    SetNonce(nonce).
    SetGas(100_000).
    AddCall(recipient, big.NewInt(0), nil).
    Build()

// User signs
transaction.SignTransaction(tx, userSigner)

// Fee payer co-signs
tx.AwaitingFeePayer = false
transaction.AddFeePayerSignature(tx, feePayerSigner)

// Broadcast
raw, _ := transaction.Serialize(tx, nil)
hash, _ := c.SendRawTransaction(ctx, raw)
```

See [examples/feepayer](examples/feepayer) for a complete dual-sign broadcast example.

## Keychain V2 (access key signing)

Sign transactions using an access key instead of the root account key:

```go
import "github.com/BoyaaLabs/boyaa-core/pkg/keychain"

accessKeySigner, _ := signer.NewSigner("0x<access-key-hex>")
rootAccount := common.HexToAddress("0x<root-account>")

tx := transaction.NewBuilder(big.NewInt(transaction.ChainIdMainnet)).
    SetNonce(nonce).
    SetGas(100_000).
    AddCall(recipient, big.NewInt(0), nil).
    Build()

keychain.SignWithAccessKey(tx, accessKeySigner, rootAccount)

raw, _ := transaction.Serialize(tx, nil)
hash, _ := c.SendRawTransaction(ctx, raw)
```

Keychain helpers also provide selectors for on-chain key management: `AuthorizeKeySelector`, `RevokeKeySelector`, `UpdateSpendingLimitSelector`, `GetKeySelector`, `GetTransactionKeySelector`, and `EncodeGetRemainingLimitCalldata` for querying spending limits.

## Configuration and chain constants

Chain constants defined in `pkg/transaction`:

| Constant | Value | Description |
|----------|-------|-------------|
| `ChainIdMainnet` | `266` | Boyaa mainnet chain ID |
| `RpcUrlMainnet` | `https://rpc.boyaa.xyz` | Mainnet RPC endpoint |
| `ChainIdTestnet` | `1434` | Boyaa Test chain ID |
| `RpcUrlTestnet` | `http://localhost:8545` | Boyaa Test default RPC (override with `BOYAA_RPC_URL`) |
| `NonceManagerAddress` | — | Contract address for 2D nonce queries |
| `DefaultNonceKey` | `0` | Default nonce key for sequential transactions |

### Environment variables

Example apps and tests read configuration from environment variables:

| Variable | Purpose |
|----------|---------|
| `BOYAA_RPC_URL` | RPC endpoint URL |
| `BOYAA_PRIVATE_KEY` | Sender private key (hex) |
| `BOYAA_RECIPIENT_ADDRESS` | Recipient address |
| `BOYAA_CHAIN_ID` | Chain ID (defaults to mainnet 266) |
| `BOYAA_RPC_USERNAME` | HTTP basic auth username (optional) |
| `BOYAA_RPC_PASSWORD` | HTTP basic auth password (optional) |
| `BOYAA_FEE_PAYER_PRIVATE_KEY` | Fee payer private key (feepayer example) |

## Examples

| Example | Description |
|---------|-------------|
| [examples/simple-send](examples/simple-send) | Single transfer: get nonce, build, sign, serialize, send |
| [examples/parallel-nonces](examples/parallel-nonces) | 2D nonce: fetch nonces for multiple NonceKeys and send transactions concurrently |
| [examples/feepayer](examples/feepayer) | Gas sponsorship: build a sponsored tx, user signs, fee payer co-signs, then broadcast |

## API reference

### `transaction` — Transaction building, signing, and serialization

**Types:**

| Type | Description |
|------|-------------|
| `Tx` | Boyaa chain transaction (account abstraction format) |
| `Call` | Single call in a tx (`To`, `Value`, `Data`); one tx can have multiple Calls |
| `AccessList` / `AccessTuple` | EIP-2930 access list |
| `TransactionReceipt` | Full receipt from `eth_getTransactionReceipt` |
| `Log` | Single event log entry from a receipt |
| `Builder` | Fluent API for building transactions |

**Builder methods:**

| Method | Description |
|--------|-------------|
| `NewBuilder(chainID ...*big.Int)` | Create a builder (defaults to mainnet if no chainID) |
| `SetGas(gas)` | Set gas limit |
| `SetMaxFeePerGas(fee)` | Set max fee per gas |
| `SetMaxPriorityFeePerGas(fee)` | Set max priority fee per gas |
| `SetNonce(nonce)` | Set nonce value |
| `SetNonceKey(key)` | Set 2D nonce sequence key |
| `SetValidBefore(ts)` | Set expiry timestamp |
| `SetValidAfter(ts)` | Set activation timestamp |
| `SetSponsored(bool)` | Mark tx as awaiting fee payer signature |
| `AddCall(to, value, data)` | Add a call to the transaction |
| `AddContractCreation(value, data)` | Add a contract creation call (nil `to`) |
| `AddAccessListEntry(address, storageKeys)` | Add an access list entry |
| `Build()` | Return the built `*Tx` |
| `BuildAndValidate()` | Build and validate, return `(*Tx, error)` |

**Signing functions:**

| Function | Description |
|----------|-------------|
| `SignTransaction(tx, signer)` | Sign the tx with the sender's private key |
| `AddFeePayerSignature(tx, signer)` | Add fee payer co-signature (tx must already have sender signature) |
| `VerifySignature(tx)` | Verify sender signature, return recovered address |
| `VerifyFeePayerSignature(tx, sender)` | Verify fee payer signature |
| `VerifyDualSignatures(tx)` | Verify both sender and fee payer signatures |
| `GetSignPayload(tx)` | Get the hash the sender should sign |
| `GetFeePayerSignPayload(tx, sender)` | Get the hash the fee payer should sign |
| `ComputeHash(serialized)` | Keccak256 hash of serialized tx bytes |

**Serialization:**

| Function | Description |
|----------|-------------|
| `Serialize(tx, opts)` | Serialize tx to hex string (`0x76` or `0x78` prefix) |
| `SerializeForSigning(tx)` | Serialize payload for sender signing (no signature) |
| `SerializeForFeePayerSigning(tx, sender)` | Serialize payload for fee payer signing (`0x78`) |
| `Deserialize(hex)` | Deserialize hex back to `*Tx` |

**Tx methods:**

| Method | Description |
|--------|-------------|
| `Validate()` | Check tx validity before signing/serialization |
| `Hash()` | Keccak256 hash of the fully signed tx (on-chain tx hash) |
| `Clone()` | Deep-copy the tx (signatures not copied) |
| `IsExpired(currentTime)` | Check if tx has expired |
| `IsActive(currentTime)` | Check if tx is active |
| `HasFeePayerSignature()` | Whether the tx has a fee payer signature |
| `MergeReceipt(receipt)` | Copy receipt info into tx's RPC context fields |

### `client` — HTTP JSON-RPC client

| Method | Description |
|--------|-------------|
| `New(rpcURL, ...Option)` | Create a client (`WithAuth`, `WithTimeout`, `WithHTTPClient`) |
| `SendRawTransaction(ctx, hex)` | Broadcast raw tx (async) |
| `SendRawTransactionSync(ctx, hex)` | Broadcast and wait for inclusion |
| `SendRawTransactionWithMethod(ctx, method, hex)` | Send with custom RPC method |
| `GetTransactionCount(ctx, address)` | Get nonce for default key (0) |
| `GetNonce(ctx, address, nonceKey)` | Get 2D nonce for a specific key |
| `GetTransactionByHash(ctx, hash)` | Query tx by hash (returns `*transaction.Tx`) |
| `GetTransactionReceipt(ctx, hash)` | Get full receipt |
| `GetBlockNumber(ctx)` | Current block number |
| `GetChainID(ctx)` | Chain ID from node |
| `SignTransaction(ctx, tx)` | Node-side signing (`eth_signTransaction`) |
| `SendBatch(ctx, batch)` | Send multiple requests in one HTTP call |
| `SendRequest(ctx, method, params...)` | Arbitrary JSON-RPC request |

### `signer` — ECDSA signing

| Function / Method | Description |
|-------------------|-------------|
| `NewSigner(privateKeyHex)` | Create signer from hex private key |
| `NewSignerFromKey(ecdsaKey)` | Create signer from existing `*ecdsa.PrivateKey` |
| `signer.Address()` | Get Ethereum address |
| `signer.Sign(hash)` | Sign a hash, return `*Signature` (R, S, YParity) |
| `signer.SignData(data)` | Keccak256 + sign |
| `signer.VerifySignature(hash, sig)` | Verify signature against this signer's address |
| `RecoverAddress(hash, sig)` | Recover signer address from hash and signature |

### `keychain` — Keychain V2 access-key management

| Function | Description |
|----------|-------------|
| `SignWithAccessKey(tx, accessKeySigner, rootAccount)` | Sign tx with an access key |
| `BuildKeychainSignature(innerSig, rootAccount)` | Build raw keychain signature bytes (`0x04 \|\| root(20) \|\| sig(65)`) |
| `ParseKeychainSignature(sig)` | Parse keychain signature into components |
| `VerifyAccessKeySignature(tx)` | Verify and return access key address + root account |
| `IsKeychainSignature(sig)` | Check if bytes are a keychain signature |
| `ValidateAccessKeySignature(sig)` | Validate keychain signature format |
| `EncodeGetRemainingLimitCalldata(account, keyID, token)` | Encode calldata for `getRemainingLimit` |
| `GetKeychainAddress()` | Get AccountKeychain precompile address |

**On-chain management selectors:** `AuthorizeKeySelector`, `RevokeKeySelector`, `UpdateSpendingLimitSelector`, `GetKeySelector`, `GetTransactionKeySelector`.

### `testutil` — Test helpers

| Function | Description |
|----------|-------------|
| `GetTestKey(envKey)` | Read private key from env var; returns `("", false)` if unset |

## Testing

Unit tests read private keys from environment variables only; if unset, those tests are skipped. No keys are stored in the repo.

| Variable | Purpose |
|----------|---------|
| `BOYAA_TEST_SENDER_KEY` | Sender test key |
| `BOYAA_TEST_OTHER_KEY` | Second key (multi-address cases) |
| `BOYAA_TEST_FEE_PAYER_KEY` | Fee payer key (dual-sign cases) |
| `BOYAA_TEST_ROOT_KEY` | Keychain root account key |
| `BOYAA_TEST_ACCESS_KEY` | Keychain access key |

```bash
# Unit tests (pkg/transaction, pkg/signer, pkg/client, pkg/keychain)
make test
# or
go test -race ./pkg/...

# Format check, go vet, and unit tests
make check

# Unit tests with coverage report
make test-coverage

# Integration tests (require BOYAA_RPC_URL; skipped if unset)
BOYAA_RPC_URL=https://rpc.boyaa.xyz go test -v ./tests/...
# or
make integration
```

### Fuzz testing

```bash
# Run a single fuzz test
make fuzz FUZZ=FuzzTestName PKG=./pkg/transaction/

# Run all fuzz tests sequentially (default 10s each; override with FUZZTIME)
make fuzz-all

# Custom duration
make fuzz-all FUZZTIME=1m
```

## Build

```bash
make check           # gofmt + go vet + unit tests
make build_examples  # build examples into bin/
make test-coverage   # unit tests with HTML coverage report
make fix             # gofmt -s + go mod tidy
make docs            # start godoc server at http://localhost:6060
make clean           # remove bin/, coverage files
```

## Package layout

```
pkg/
├── transaction/   Tx, Call, AccessList; Builder; RLP serialize/deserialize;
│                  signing payload; signature verification; receipt; JSON codec
├── client/        HTTP JSON-RPC: SendRawTransaction, GetNonce (2D), GetTransactionReceipt,
│                  GetBlockNumber, GetChainID, SendBatch, etc.
├── signer/        ECDSA key wrapper; Sign, RecoverAddress, VerifySignature
├── keychain/      Keychain V2 access-key signing, parsing, verification, on-chain helpers
└── testutil/      Test helpers (read keys from env)

examples/
├── simple-send/        Single transfer
├── parallel-nonces/    2D nonce parallel transactions
└── feepayer/           Gas sponsorship dual-sign broadcast
```

## Typical call flow

```
client.New(rpcURL)
signer.NewSigner(privateKey)
    ↓
client.GetNonce / GetTransactionCount
    ↓
transaction.NewBuilder().SetNonce(...).AddCall(...).Build()
    ↓
transaction.SignTransaction(tx, signer)
    ↓  [optional: gas sponsorship]
    ├─ transaction.AddFeePayerSignature(tx, feePayerSigner)
    ↓
transaction.Serialize(tx, nil)
    ↓
client.SendRawTransaction(ctx, raw)
    ↓
client.GetTransactionReceipt(ctx, txHash)
```

## Boyaa Test

Using Boyaa Test (ChainID: 1434, token: BYC):

```bash
# 2D nonce parallel sends
BOYAA_RPC_URL=<testnet-rpc> BOYAA_CHAIN_ID=1434 \
  BOYAA_PRIVATE_KEY=0x... BOYAA_RECIPIENT_ADDRESS=0x... \
  go run ./examples/parallel-nonces

# Gas sponsorship
BOYAA_RPC_URL=<testnet-rpc> BOYAA_CHAIN_ID=1434 \
  BOYAA_PRIVATE_KEY=0x... BOYAA_FEE_PAYER_PRIVATE_KEY=0x... \
  BOYAA_RECIPIENT_ADDRESS=0x... \
  go run ./examples/feepayer
```
