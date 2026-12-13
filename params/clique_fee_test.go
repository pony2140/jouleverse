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

import (
	"math/big"
	"testing"
)

// TestFeeRecipientActivation pins the per-chain table. The important property
// is the nil on the mainnet: while the community is upgrading, the binary must
// behave exactly like the previous release, and "not activated" is what makes
// the header field stay zero.
func TestFeeRecipientActivation(t *testing.T) {
	mainnet := big.NewInt(JouleverseMainnetChainID)
	testnet := big.NewInt(JouleverseTestnetChainID)

	if got := FeeRecipientActivation(mainnet); got != nil {
		t.Errorf("mainnet activation = %v, want nil until the height is agreed", got)
	}
	if got := FeeRecipientActivation(testnet); got == nil || got.Sign() != 0 {
		t.Errorf("testnet activation = %v, want 0", got)
	}
	for _, id := range []int64{1, 3, 4, 5, 1337, 11155111} {
		if got := FeeRecipientActivation(big.NewInt(id)); got != nil {
			t.Errorf("chain %d activation = %v, want nil", id, got)
		}
	}
	if got := FeeRecipientActivation(nil); got != nil {
		t.Errorf("nil chain id activation = %v, want nil", got)
	}
}

// TestFeeRecipientActivationUnlistedCliqueChain guards the case that matters
// for tests and for any other Clique network: AllCliqueProtocolChanges must not
// get the feature implicitly, or every existing Clique test would start
// producing headers the previous release rejects.
func TestFeeRecipientActivationUnlistedCliqueChain(t *testing.T) {
	if got := FeeRecipientActivation(AllCliqueProtocolChanges.ChainID); got != nil {
		t.Errorf("AllCliqueProtocolChanges activation = %v, want nil", got)
	}
}

// TestActivationHeightConversion pins the sentinel handling that replaces the
// old mutable package variable.
//
// The height constants are consts now, so a test can no longer rewrite the
// production value to see what happens. What is worth pinning instead is the
// mapping itself: the unset sentinel must become nil, and every real height
// including 0 must survive as a non-nil value. If 0 were ever folded into the
// sentinel, the testnet would silently lose the feature.
func TestActivationHeightConversion(t *testing.T) {
	if got := activationHeight(FeeRecipientActivationUnset); got != nil {
		t.Errorf("unset sentinel = %v, want nil", got)
	}
	for _, height := range []uint64{0, 1, 1_000_000, 2140000} {
		got := activationHeight(height)
		if got == nil {
			t.Fatalf("height %d mapped to nil", height)
		}
		if got.Uint64() != height {
			t.Errorf("height %d mapped to %v", height, got)
		}
	}
}

// TestFeeRecipientActivationShipsInert is the property the release depends on:
// while the community is still upgrading, the mainnet constant must be the
// sentinel, so that a block sealed by this binary is identical to one sealed by
// the previous release. This test failing means someone set the height without
// meaning to, which is a hard fork.
func TestFeeRecipientActivationShipsInert(t *testing.T) {
	if JouleverseMainnetFeeRecipientActivation != FeeRecipientActivationUnset {
		t.Fatalf("mainnet fee recipient activation = %d, want the unset sentinel until the height is agreed and announced",
			JouleverseMainnetFeeRecipientActivation)
	}
	if JouleverseTestnetFeeRecipientActivation != 0 {
		t.Fatalf("testnet fee recipient activation = %d, want 0", JouleverseTestnetFeeRecipientActivation)
	}
}
