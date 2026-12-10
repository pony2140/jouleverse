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

package clique

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
)

const testCliqueClique = "0x70ab5f6bd6f2ba1f7dcff3be29b0d23b3cfd9b4f"

// fieldFor is the value a block at height number, sealed by signer, should
// carry in MixDigest.
func fieldFor(engine *Clique, number int64, signer common.Address) common.Hash {
	return engine.FeeRecipientField(big.NewInt(number), signer)
}

// TestFeeRecipientField covers the three cases that all mean "pay the signer".
// The first two are obvious; the third is the point of the whole change: a node
// that fills in its own signer address must produce exactly the same header as
// one that left the setting empty, because otherwise it would publish a field
// that nodes on the previous release reject.
func TestFeeRecipientField(t *testing.T) {
	signer := common.HexToAddress(testCliqueClique)
	other := common.HexToAddress("0x1111111111111111111111111111111111111111")

	cases := []struct {
		name    string
		chainID *big.Int
		number  int64
		set     common.Address
		want    common.Hash
	}{
		{
			name:    "no chain id means never active",
			chainID: nil,
			number:  1_000_000,
			set:     other,
			want:    common.Hash{},
		},
		{
			name:    "unlisted chain id means never active",
			chainID: big.NewInt(1337),
			number:  1_000_000,
			set:     other,
			want:    common.Hash{},
		},
		{
			name:    "active but nothing configured",
			chainID: big.NewInt(params.JouleverseTestnetChainID),
			number:  1,
			set:     common.Address{},
			want:    common.Hash{},
		},
		{
			name:    "active but recipient is the signer",
			chainID: big.NewInt(params.JouleverseTestnetChainID),
			number:  1,
			set:     signer,
			want:    common.Hash{},
		},
		{
			name:    "active with a distinct recipient",
			chainID: big.NewInt(params.JouleverseTestnetChainID),
			number:  1,
			set:     other,
			want:    common.HexToHash("0x0000000000000000000000001111111111111111111111111111111111111111"),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := New(&params.CliqueConfig{}, tc.chainID, rawdb.NewMemoryDatabase())
			if tc.set != (common.Address{}) {
				engine.SetFeeRecipient(tc.set)
			}
			if got := fieldFor(engine, tc.number, signer); got != tc.want {
				t.Fatalf("field = %x, want %x", got, tc.want)
			}
		})
	}
}

// TestFeeRecipientFieldRespectsActivation checks the height gate: below it the
// field must stay zero no matter how the node is configured.
func TestFeeRecipientFieldRespectsActivation(t *testing.T) {
	// The testnet activates at genesis, so use a mainnet engine to exercise a
	// non-zero, not-yet-set height.
	saved := params.FeeRecipientActivation(big.NewInt(params.JouleverseMainnetChainID))
	if saved != nil {
		t.Skip("mainnet activation already set in params; this test needs it unset")
	}
	engine := New(&params.CliqueConfig{}, big.NewInt(params.JouleverseMainnetChainID), rawdb.NewMemoryDatabase())
	engine.SetFeeRecipient(common.HexToAddress("0x2222222222222222222222222222222222222222"))

	if got := fieldFor(engine, 500_000, common.HexToAddress(testCliqueClique)); got != (common.Hash{}) {
		t.Fatalf("mainnet field below activation = %x, want zero", got)
	}
}

// TestFeeRecipientRoundTrip checks that what Prepare writes is what the read
// side interprets, which is the only thing that matters for consensus.
func TestFeeRecipientRoundTrip(t *testing.T) {
	engine := New(&params.CliqueConfig{}, big.NewInt(params.JouleverseTestnetChainID), rawdb.NewMemoryDatabase())
	recipient := common.HexToAddress("0x3333333333333333333333333333333333333333")
	engine.SetFeeRecipient(recipient)

	header := &types.Header{Number: big.NewInt(1), MixDigest: engine.FeeRecipientField(big.NewInt(1), common.HexToAddress(testCliqueClique))}

	got, ok := engine.FeeRecipient(header)
	if !ok {
		t.Fatal("recipient not recognised")
	}
	if got != recipient {
		t.Fatalf("recipient = %v, want %v", got, recipient)
	}
}

// TestFeeRecipientReadIgnoresUnsetField makes sure a zero field falls back to
// the signer, which is what every block produced before the feature existed
// looks like.
func TestFeeRecipientReadIgnoresUnsetField(t *testing.T) {
	engine := New(&params.CliqueConfig{}, big.NewInt(params.JouleverseTestnetChainID), rawdb.NewMemoryDatabase())
	engine.SetFeeRecipient(common.HexToAddress("0x4444444444444444444444444444444444444444"))

	header := &types.Header{Number: big.NewInt(1)}
	if _, ok := engine.FeeRecipient(header); ok {
		t.Fatal("zero field must not be reported as a recipient")
	}
}

// TestFeeRecipientReadRejectsBadPadding pins the ambiguity guard: the high 12
// bytes must be zero so the field can never be mistaken for a fork protection
// marker, which would use all 32 bytes.
func TestFeeRecipientReadRejectsBadPadding(t *testing.T) {
	engine := New(&params.CliqueConfig{}, big.NewInt(params.JouleverseTestnetChainID), rawdb.NewMemoryDatabase())

	header := &types.Header{Number: big.NewInt(1)}
	copy(header.MixDigest[12:], common.HexToAddress("0x5555555555555555555555555555555555555555").Bytes())
	header.MixDigest[0] = 0x01

	if _, ok := engine.FeeRecipient(header); ok {
		t.Fatal("field with non-zero padding must not be read as a recipient")
	}
}
