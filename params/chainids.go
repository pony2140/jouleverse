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

// Chain IDs named by the per-chain rule tables in this package.
//
// They live in one file because several tables key off the same numbers
// (RegulationFor, FeeRecipientActivation, RewardFor). Declaring them next to
// each table duplicated the constants and made a merge collision certain; this
// is the single definition.
const (
	// JouleverseMainnetChainID identifies the Jouleverse mainnet.
	JouleverseMainnetChainID = 3666

	// JouleverseTestnetChainID identifies the Jouleverse testnet.
	JouleverseTestnetChainID = 3888

	// EthereumMainnetChainID is the chain ID of the Ethereum main network. It
	// is mapped in this package only because the upstream test fixtures use it;
	// this binary does not sync Ethereum mainnet.
	EthereumMainnetChainID = 1

	// LocalDevChainID is the conventional chain ID for a local development
	// chain (Hardhat, Ganache). It is never a deployed network.
	LocalDevChainID = 1337
)
