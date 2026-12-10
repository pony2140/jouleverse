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

// TestFeeRecipientActivationMainnetHeight documents what setting the height
// does, using a local copy so the production value stays untouched.
func TestFeeRecipientActivationMainnetHeight(t *testing.T) {
	saved := feeRecipientMainnet
	defer func() { feeRecipientMainnet = saved }()

	feeRecipientMainnet = big.NewInt(1_000_000)

	if got := FeeRecipientActivation(big.NewInt(JouleverseMainnetChainID)); got == nil || got.Cmp(big.NewInt(1_000_000)) != 0 {
		t.Fatalf("activation = %v, want 1000000", got)
	}
	// The testnet must not inherit the mainnet height.
	if got := FeeRecipientActivation(big.NewInt(JouleverseTestnetChainID)); got == nil || got.Sign() != 0 {
		t.Errorf("testnet activation = %v, want 0", got)
	}
}
