package transaction

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/google/go-cmp/cmp"
)

var cmpOpts = []cmp.Option{
	cmp.Comparer(func(x, y *big.Int) bool {
		if x == nil && y == nil {
			return true
		}
		if x == nil || y == nil {
			return false
		}
		return x.Cmp(y) == 0
	}),
}

func addrPtr(addr common.Address) *common.Address {
	return &addr
}
