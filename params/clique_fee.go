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

// FeeRecipientActivationUnset marks a chain on which a block may never carry a
// fee recipient.
//
// It is deliberately not 0. Zero means "active from genesis", which is what the
// testnet uses, so 0 cannot double as the not-configured sentinel. The maximum
// block number is unreachable in practice: at 15 seconds per block it is over
// eight billion years away.
const FeeRecipientActivationUnset uint64 = 1<<64 - 1

// JouleverseMainnetFeeRecipientActivation is the mainnet block height from which
// a Clique block may carry a fee recipient in header.MixDigest.
//
// It ships as FeeRecipientActivationUnset, which makes the feature byte for
// byte inert: Prepare leaves the field zero, so a block sealed by this binary is
// identical to one sealed by the previous release. Change this line only in the
// release that turns the feature on, after the upgrade window has been
// announced.
//
// This is a consensus constant, not a node setting. It decides at which height
// a non-zero mix digest starts being accepted instead of rejected, so two nodes
// with different values reject each other's blocks. Unlike the transfer ban,
// this failure is loud: the node behind simply stops at the last block it could
// verify.
//
// The height is a promise; the calendar date is an estimate. At 15s per block
// one day is 5760 blocks, so a two month window is roughly 350k blocks. If a
// signer is down for a while the date slips and the height does not, which is
// the property we want.
const JouleverseMainnetFeeRecipientActivation uint64 = FeeRecipientActivationUnset

// JouleverseTestnetFeeRecipientActivation is the testnet height, active from
// genesis. The testnet exists to exercise this before the mainnet does.
const JouleverseTestnetFeeRecipientActivation uint64 = 0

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
		return activationHeight(JouleverseMainnetFeeRecipientActivation)
	case JouleverseTestnetChainID:
		return activationHeight(JouleverseTestnetFeeRecipientActivation)
	default:
		return nil
	}
}

// activationHeight converts a uint64 height constant to the *big.Int the header
// code works in, mapping the unset sentinel to nil.
func activationHeight(height uint64) *big.Int {
	if height == FeeRecipientActivationUnset {
		return nil
	}
	return new(big.Int).SetUint64(height)
}
