// Copyright (C) 2019, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package avax

import (
	"github.com/ava-labs/avalanchego/cache"
	"github.com/ava-labs/avalanchego/database"
	"github.com/ava-labs/avalanchego/ids"
)

const (
	codecVersion = 0
)

// Addressable is the interface a feature extension must provide to be able to
// be tracked as a part of the utxo set for a set of addresses
type Addressable interface {
	Addresses() [][]byte
}

// PruneBlock shares the accepted block's versioned batch. Genesis, active
// state, transactions and validator-set diffs have separate lifetimes.
func PruneBlock[B any](
	height, history uint64,
	heights, blocks database.Database,
	heightCache cache.Cacher[uint64, ids.ID],
	blockCache cache.Cacher[ids.ID, B],
) error {
	if history == 0 || height == 0 || height-1 <= history {
		return nil
	}
	expired := height - history - 1
	key := database.PackUInt64(expired)
	id, err := database.GetID(heights, key)
	if err == database.ErrNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	heightCache.Evict(expired)
	blockCache.Evict(id)
	if err := heights.Delete(key); err != nil {
		return err
	}
	return blocks.Delete(id[:])
}
