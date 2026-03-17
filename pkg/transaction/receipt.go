package transaction

import (
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// Log is a single event log entry from a transaction receipt.
type Log struct {
	Address     common.Address `json:"-"`
	Topics      []common.Hash  `json:"-"`
	Data        []byte         `json:"-"`
	BlockNumber uint64         `json:"-"`
	TxHash      common.Hash    `json:"-"`
	TxIndex     uint64         `json:"-"`
	BlockHash   common.Hash    `json:"-"`
	LogIndex    uint64         `json:"-"`
	Removed     bool           `json:"-"`
}

type logJSON struct {
	Address     string   `json:"address"`
	Topics      []string `json:"topics"`
	Data        string   `json:"data"`
	BlockNumber string   `json:"blockNumber"`
	TxHash      string   `json:"transactionHash"`
	TxIndex     string   `json:"transactionIndex"`
	BlockHash   string   `json:"blockHash"`
	LogIndex    string   `json:"logIndex"`
	Removed     bool     `json:"removed"`
}

func (l Log) MarshalJSON() ([]byte, error) {
	lj := logJSON{
		Address:     l.Address.Hex(),
		Data:        encodeBytesHex(l.Data),
		BlockNumber: encodeUint64Hex(l.BlockNumber),
		TxHash:      l.TxHash.Hex(),
		TxIndex:     encodeUint64Hex(l.TxIndex),
		BlockHash:   l.BlockHash.Hex(),
		LogIndex:    encodeUint64Hex(l.LogIndex),
		Removed:     l.Removed,
	}
	lj.Topics = make([]string, len(l.Topics))
	for i, t := range l.Topics {
		lj.Topics[i] = t.Hex()
	}
	return json.Marshal(lj)
}

func (l *Log) UnmarshalJSON(data []byte) error {
	var lj logJSON
	if err := json.Unmarshal(data, &lj); err != nil {
		return err
	}
	l.Address = common.HexToAddress(lj.Address)
	b, err := decodeBytesHex(lj.Data)
	if err != nil {
		return fmt.Errorf("log data: %w", err)
	}
	l.Data = b
	l.BlockNumber, err = decodeUint64Hex(lj.BlockNumber)
	if err != nil {
		return fmt.Errorf("log blockNumber: %w", err)
	}
	l.TxHash = common.HexToHash(lj.TxHash)
	l.TxIndex, err = decodeUint64Hex(lj.TxIndex)
	if err != nil {
		return fmt.Errorf("log txIndex: %w", err)
	}
	l.BlockHash = common.HexToHash(lj.BlockHash)
	l.LogIndex, err = decodeUint64Hex(lj.LogIndex)
	if err != nil {
		return fmt.Errorf("log logIndex: %w", err)
	}
	l.Removed = lj.Removed
	l.Topics = make([]common.Hash, len(lj.Topics))
	for i, t := range lj.Topics {
		l.Topics[i] = common.HexToHash(t)
	}
	return nil
}

// TransactionReceipt is the full receipt returned by eth_getTransactionReceipt.
type TransactionReceipt struct {
	TxHash            common.Hash     `json:"-"`
	BlockHash         common.Hash     `json:"-"`
	BlockNumber       *big.Int        `json:"-"`
	TransactionIndex  uint64          `json:"-"`
	From              common.Address  `json:"-"`
	To                *common.Address `json:"-"`
	ContractAddress   *common.Address `json:"-"`
	GasUsed           uint64          `json:"-"`
	CumulativeGasUsed uint64          `json:"-"`
	EffectiveGasPrice *big.Int        `json:"-"`
	Status            uint64          `json:"-"` // 1=success, 0=failure
	Logs              []Log           `json:"-"`
	LogsBloom         []byte          `json:"-"`
	TxType            uint64          `json:"-"`
}

// Success returns true when the receipt status indicates success (1).
func (r *TransactionReceipt) Success() bool {
	return r.Status == 1
}

type receiptJSON struct {
	TxHash            string   `json:"transactionHash"`
	BlockHash         string   `json:"blockHash"`
	BlockNumber       string   `json:"blockNumber"`
	TransactionIndex  string   `json:"transactionIndex"`
	From              string   `json:"from"`
	To                string   `json:"to,omitempty"`
	ContractAddress   string   `json:"contractAddress,omitempty"`
	GasUsed           string   `json:"gasUsed"`
	CumulativeGasUsed string   `json:"cumulativeGasUsed"`
	EffectiveGasPrice string   `json:"effectiveGasPrice,omitempty"`
	Status            string   `json:"status"`
	Logs              []logJSON `json:"logs"`
	LogsBloom         string   `json:"logsBloom,omitempty"`
	Type              string   `json:"type,omitempty"`
}

func (r TransactionReceipt) MarshalJSON() ([]byte, error) {
	rj := receiptJSON{
		TxHash:            r.TxHash.Hex(),
		BlockHash:         r.BlockHash.Hex(),
		BlockNumber:       encodeBigIntHex(r.BlockNumber),
		TransactionIndex:  encodeUint64Hex(r.TransactionIndex),
		From:              r.From.Hex(),
		GasUsed:           encodeUint64Hex(r.GasUsed),
		CumulativeGasUsed: encodeUint64Hex(r.CumulativeGasUsed),
		EffectiveGasPrice: encodeBigIntHex(r.EffectiveGasPrice),
		Status:            encodeUint64Hex(r.Status),
		LogsBloom:         encodeBytesHex(r.LogsBloom),
		Type:              encodeUint64Hex(r.TxType),
	}
	if r.To != nil {
		rj.To = r.To.Hex()
	}
	if r.ContractAddress != nil {
		rj.ContractAddress = r.ContractAddress.Hex()
	}
	rj.Logs = make([]logJSON, len(r.Logs))
	for i, l := range r.Logs {
		topics := make([]string, len(l.Topics))
		for j, t := range l.Topics {
			topics[j] = t.Hex()
		}
		rj.Logs[i] = logJSON{
			Address:     l.Address.Hex(),
			Data:        encodeBytesHex(l.Data),
			BlockNumber: encodeUint64Hex(l.BlockNumber),
			TxHash:      l.TxHash.Hex(),
			TxIndex:     encodeUint64Hex(l.TxIndex),
			BlockHash:   l.BlockHash.Hex(),
			LogIndex:    encodeUint64Hex(l.LogIndex),
			Removed:     l.Removed,
			Topics:      topics,
		}
	}
	return json.Marshal(rj)
}

func (r *TransactionReceipt) UnmarshalJSON(data []byte) error {
	var rj receiptJSON
	if err := json.Unmarshal(data, &rj); err != nil {
		return err
	}
	var err error

	r.TxHash = common.HexToHash(rj.TxHash)
	r.BlockHash = common.HexToHash(rj.BlockHash)

	if rj.BlockNumber != "" {
		r.BlockNumber, err = decodeBigIntHex(rj.BlockNumber)
		if err != nil {
			return fmt.Errorf("receipt blockNumber: %w", err)
		}
	}

	r.TransactionIndex, err = decodeUint64Hex(rj.TransactionIndex)
	if err != nil {
		return fmt.Errorf("receipt transactionIndex: %w", err)
	}

	if rj.From != "" {
		r.From = common.HexToAddress(rj.From)
	}
	if rj.To != "" {
		to := common.HexToAddress(rj.To)
		r.To = &to
	}
	if rj.ContractAddress != "" {
		ca := common.HexToAddress(rj.ContractAddress)
		r.ContractAddress = &ca
	}

	r.GasUsed, err = decodeUint64Hex(rj.GasUsed)
	if err != nil {
		return fmt.Errorf("receipt gasUsed: %w", err)
	}
	r.CumulativeGasUsed, err = decodeUint64Hex(rj.CumulativeGasUsed)
	if err != nil {
		return fmt.Errorf("receipt cumulativeGasUsed: %w", err)
	}

	if rj.EffectiveGasPrice != "" {
		r.EffectiveGasPrice, err = decodeBigIntHex(rj.EffectiveGasPrice)
		if err != nil {
			return fmt.Errorf("receipt effectiveGasPrice: %w", err)
		}
	}

	r.Status, err = decodeUint64Hex(rj.Status)
	if err != nil {
		return fmt.Errorf("receipt status: %w", err)
	}

	if rj.LogsBloom != "" {
		r.LogsBloom, err = decodeBytesHex(rj.LogsBloom)
		if err != nil {
			return fmt.Errorf("receipt logsBloom: %w", err)
		}
	}

	r.TxType, err = decodeUint64Hex(rj.Type)
	if err != nil {
		return fmt.Errorf("receipt type: %w", err)
	}

	r.Logs = make([]Log, len(rj.Logs))
	for i, lj := range rj.Logs {
		l := Log{
			Address:   common.HexToAddress(lj.Address),
			TxHash:    common.HexToHash(lj.TxHash),
			BlockHash: common.HexToHash(lj.BlockHash),
			Removed:   lj.Removed,
		}
		l.Data, err = decodeBytesHex(lj.Data)
		if err != nil {
			return fmt.Errorf("receipt logs[%d] data: %w", i, err)
		}
		l.BlockNumber, err = decodeUint64Hex(lj.BlockNumber)
		if err != nil {
			return fmt.Errorf("receipt logs[%d] blockNumber: %w", i, err)
		}
		l.TxIndex, err = decodeUint64Hex(lj.TxIndex)
		if err != nil {
			return fmt.Errorf("receipt logs[%d] txIndex: %w", i, err)
		}
		l.LogIndex, err = decodeUint64Hex(lj.LogIndex)
		if err != nil {
			return fmt.Errorf("receipt logs[%d] logIndex: %w", i, err)
		}
		l.Topics = make([]common.Hash, len(lj.Topics))
		for j, t := range lj.Topics {
			l.Topics[j] = common.HexToHash(t)
		}
		r.Logs[i] = l
	}

	return nil
}

// MergeReceipt copies receipt information into the Tx's RPC context fields.
func (tx *Tx) MergeReceipt(r *TransactionReceipt) {
	if r == nil {
		return
	}
	tx.TxHash = r.TxHash
	tx.BlockHash = r.BlockHash
	tx.BlockNumber = r.BlockNumber
	tx.TransactionIndex = r.TransactionIndex
	tx.GasUsed = r.GasUsed
	tx.Status = r.Status
	tx.TxType = r.TxType
}
