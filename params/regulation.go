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

// Regulation describes the native-token transfer rules of a chain.
//
// The rules are derived from the chain ID rather than read from node
// configuration. Consensus rules must be identical on every node; keeping them
// in a local config file meant that editing that file silently produced a
// different validation result and split the network.
type Regulation struct {
	// ActivationHeight is the block height at which the transfer rules below
	// become enforceable. Blocks strictly below it are accepted without any
	// transfer check, which allows nodes to blind-sync history that was
	// produced under earlier settings.
	//
	// nil means the rules are never enforced.
	ActivationHeight *big.Int

	// Limit is the maximum tx.Value a sender may transfer without being on the
	// allow list. nil and zero are equivalent: no transfer of a non-zero value
	// is permitted.
	Limit *big.Int

	// Allow lists senders that may transfer any amount even above Limit.
	Allow []string

	// Deny lists senders that may never transfer a non-zero amount.
	Deny []string
}

// EnforcedAt reports whether the transfer rules apply to a block at the given
// height.
func (r Regulation) EnforcedAt(height *big.Int) bool {
	if r.ActivationHeight == nil {
		return false
	}
	if height == nil {
		return false
	}
	return height.Cmp(r.ActivationHeight) >= 0
}

// RegulationFor returns the transfer rules for the given chain ID.
//
// The mapping is fixed in code on purpose: a modified config file must not be
// able to change the consensus outcome of a running node.
//
//   - Jouleverse mainnet (3666) enforces the transfer ban from block 2140000,
//     the height at which native-token transfers were permanently disabled.
//   - Ethereum mainnet (1) and the local development chain (1337) are never
//     regulated. This binary syncs neither; the IDs are mapped here because
//     they are the chain IDs used by the upstream test fixtures, which move
//     native tokens freely. 1337 is the conventional local development ID
//     (Hardhat, Ganache) and is never a deployed network.
//   - Every other chain ID is not regulated. This table exists to record the
//     history of one chain, not to decide policy for somebody else's: the
//     testnet (3888) is allowed to move value because that is what a testnet
//     is for, and an unknown chain a developer spins up is not this binary's
//     business. Enforcing the ban by default would silently break both, and it
//     did: the upstream fixture chain (19763) started failing the moment the
//     default turned restrictive.
//
// The default has to be fail-open for a second reason. A chain ID that is not
// in this table is, by definition, one this binary was not built against;
// rejecting its transfers from genesis is a consensus rule invented by
// accident, and the cost of getting it wrong is a dead chain rather than a
// rejected transaction.
//
// A nil chain ID is not a chain: it only appears in partially constructed
// configurations such as the ones used by chain generation and tracing
// tooling. It is reported as unregulated so that those paths keep working.
// A real genesis file always carries a chain ID, so this case can never be
// reached by a running node.
func RegulationFor(chainID *big.Int) Regulation {
	if chainID == nil {
		return Regulation{}
	}
	if chainID.Cmp(big.NewInt(EthereumMainnetChainID)) == 0 || chainID.Cmp(big.NewInt(LocalDevChainID)) == 0 {
		return Regulation{}
	}
	if chainID.Cmp(big.NewInt(JouleverseMainnetChainID)) == 0 {
		return Regulation{
			ActivationHeight: new(big.Int).SetUint64(JouleverseMainnetTransferBanActivation),
			Limit:            big.NewInt(0),
		}
	}
	// Fail-open: an unlisted chain keeps the behaviour it had before this table
	// existed. Only the chains named above are regulated.
	return Regulation{}
}

// JouleverseMainnetTransferBanActivation is the mainnet block height at which
// the native-token transfer ban becomes enforceable.
//
// Below it no transfer is checked, which is what lets a node blind-sync history
// produced while native-token transfers were still allowed. At and above it
// every transaction is checked against Regulation.Limit.
//
// The name states the effect rather than the mechanism: "regulation" is the
// internal word for the rule set, while an operator reading a release note needs
// to know that this is the height at which transfers stop.
//
// This is a consensus constant. Two nodes with different values disagree about
// whether a transaction is valid, and the disagreement is silent: nothing is
// logged, and the two halves of the network only find out when they meet.
const JouleverseMainnetTransferBanActivation uint64 = 2140000

// TestRegulation is a permissive rule set for tests that need to move native
// tokens. Production code paths always derive their rules from
// RegulationFor(chainID) and must never consult this value.
var TestRegulation = Regulation{
	ActivationHeight: nil, // never enforced
	Limit:            nil,
}
