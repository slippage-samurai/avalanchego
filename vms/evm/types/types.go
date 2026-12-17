// Copyright (C) 2019, Ava Labs, Inc. All rights reserved.
// See the file LICENSE for licensing terms.

// Package types defines common types that are used throughout the SAE
// repository which otherwise do not have a clear package to originate from.
//
// Imports of other packages should be extremely limited to avoid circular
// dependencies.
package types

import (
	"github.com/ava-labs/libevm/common"
	"github.com/ava-labs/libevm/core/types"
	"github.com/ava-labs/libevm/ethdb"

	"github.com/ava-labs/avalanchego/database"
)

type (
	// A BlockSource returns a Block that matches both a hash and number, and a
	// boolean indicating if such a block was found.
	BlockSource func(hash common.Hash, number uint64) (*types.Block, bool)
	// A HeaderSource is equivalent to a [BlockSource] except that it only
	// returns the block header.
	HeaderSource func(hash common.Hash, number uint64) (*types.Header, bool)
)

// Compact nodes keep results in the same batch as receipts and the executed
// head, so a result can expire with its block. Other nodes keep BlockDB.
type ExecutionResults struct {
	database.HeightIndex
	Inline bool
}

func executionKey(height uint64) []byte {
	return append([]byte("sae-execution-"), database.PackUInt64(height)...)
}

func (x ExecutionResults) Write(batch ethdb.Batch, height uint64, value []byte) error {
	if x.Inline {
		return batch.Put(executionKey(height), value)
	}
	if err := x.Put(height, value); err != nil {
		return err
	}
	return x.Sync(height, height)
}

func (x ExecutionResults) Read(db ethdb.KeyValueReader, height uint64) ([]byte, error) {
	if x.Inline {
		return db.Get(executionKey(height))
	}
	return x.Get(height)
}

func (x ExecutionResults) Prune(batch ethdb.Batch, height uint64) error {
	if x.Inline {
		return batch.Delete(executionKey(height))
	}
	return nil
}

func (x ExecutionResults) Close() error {
	if x.Inline {
		return nil
	}
	return x.HeightIndex.Close()
}
