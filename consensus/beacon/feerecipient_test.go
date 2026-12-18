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

package beacon

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus"
	"github.com/ethereum/go-ethereum/core/types"
)

// feeRecipientStub is a minimal consensus.Engine that only answers the fee
// recipient lookup. The embedded nil Engine supplies the remaining methods;
// the test never calls them.
type feeRecipientStub struct {
	consensus.Engine
	recipient common.Address
	ok        bool
}

func (s *feeRecipientStub) FeeRecipient(header *types.Header) (common.Address, bool) {
	return s.recipient, s.ok
}

// TestBeaconForwardsFeeRecipient pins the delegation. chain.Engine() returns a
// *beacon.Beacon wrapper rather than the inner clique engine, so a Beacon that
// forgets to forward FeeRecipient makes the feature silently dead: blocks are
// still produced and accepted, they just pay the signer. This is the alarm.
func TestBeaconForwardsFeeRecipient(t *testing.T) {
	want := common.HexToAddress("0x6666666666666666666666666666666666666666")
	b := New(&feeRecipientStub{recipient: want, ok: true})

	got, ok := b.FeeRecipient(&types.Header{Number: big.NewInt(1)})
	if !ok {
		t.Fatal("beacon did not forward FeeRecipient to the inner engine")
	}
	if got != want {
		t.Fatalf("recipient = %v, want %v", got, want)
	}
}

// TestBeaconFeeRecipientPassesThroughUnset checks the negative answer survives
// the wrapper as well: "no recipient" must not turn into a zero address that the
// EVM then credits.
func TestBeaconFeeRecipientPassesThroughUnset(t *testing.T) {
	b := New(&feeRecipientStub{ok: false})
	if _, ok := b.FeeRecipient(&types.Header{Number: big.NewInt(1)}); ok {
		t.Fatal("unset recipient reported as set")
	}
}

// TestBeaconFeeRecipientWithoutCapability checks that an inner engine which does
// not implement FeeRecipientEngine answers "no recipient" instead of panicking.
func TestBeaconFeeRecipientWithoutCapability(t *testing.T) {
	type plainEngine struct{ consensus.Engine }
	b := New(&plainEngine{})
	if _, ok := b.FeeRecipient(&types.Header{Number: big.NewInt(1)}); ok {
		t.Fatal("engine without FeeRecipientEngine reported a recipient")
	}
}
