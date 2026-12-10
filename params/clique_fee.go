// Copyright 2026 The Jouleverse Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package params

import "math/big"

const (
	// JouleverseMainnetChainID identifies the Jouleverse mainnet.
	JouleverseMainnetChainID = 3666

	// JouleverseTestnetChainID identifies the Jouleverse testnet.
	JouleverseTestnetChainID = 3888
)

// feeRecipientMainnet is the mainnet block height from which a Clique block may
// carry a fee recipient in the header.
//
// nil means "not activated": the node behaves byte for byte like the previous
// release, which is what a binary is shipped as while the community is still
// upgrading. Set it to the agreed height in the release that turns the feature
// on, and only then.
//
// This is a consensus constant, not a node setting. It has to be identical on
// every node, because it decides at which height a non-zero mix digest starts
// being accepted instead of rejected. Two nodes with different values disagree
// about blocks, and the disagreement stays silent until the two halves of the
// network meet.
//
// The height is a promise; the calendar date is an estimate. At 15s per block
// one day is 5760 blocks, so a two month window is roughly 350k blocks. If a
// signer is down for a while the real date slips and the height does not, which
// is the property we want.
var feeRecipientMainnet *big.Int

// FeeRecipientActivation returns the block height from which header.MixDigest
// may carry a fee recipient on the given chain, or nil if the feature is never
// active there.
//
// Chains that are not listed never activate. That includes test chains built
// from AllCliqueProtocolChanges, so the existing Clique tests keep their exact
// current behaviour.
func FeeRecipientActivation(chainID *big.Int) *big.Int {
	if chainID == nil {
		return nil
	}
	switch chainID.Int64() {
	case JouleverseMainnetChainID:
		return feeRecipientMainnet
	case JouleverseTestnetChainID:
		// The testnet exists to exercise this before the mainnet does, so it is
		// active from genesis on 3888.
		return big.NewInt(0)
	default:
		return nil
	}
}
