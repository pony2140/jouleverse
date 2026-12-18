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

package eth

import (
	"bytes"
	"testing"

	"github.com/ethereum/go-ethereum/params"
)

// TestMakeExtraDataCarriesUpgradeMarker checks that every block this release
// seals opens its vanity with JVL1, which is what makes "who has upgraded"
// answerable from the chain instead of from a roll call.
func TestMakeExtraDataCarriesUpgradeMarker(t *testing.T) {
	extra := makeExtraData(nil)
	if len(extra) != int(params.MaximumExtraDataSize) {
		t.Fatalf("vanity length = %d, want %d", len(extra), params.MaximumExtraDataSize)
	}
	if !bytes.HasPrefix(extra, []byte("JVL1")) {
		t.Fatalf("vanity = %x, want JVL1 prefix", extra[:4])
	}
}

// TestMakeExtraDataKeepsConfiguredExtra checks that an explicit --miner.extradata
// is preserved after the marker rather than silently dropped.
func TestMakeExtraDataKeepsConfiguredExtra(t *testing.T) {
	extra := makeExtraData([]byte("custom"))
	if !bytes.HasPrefix(extra, []byte("JVL1custom")) {
		t.Fatalf("vanity = %x, want JVL1custom prefix", extra)
	}
	if len(extra) != int(params.MaximumExtraDataSize) {
		t.Fatalf("vanity length = %d, want %d", len(extra), params.MaximumExtraDataSize)
	}
}
