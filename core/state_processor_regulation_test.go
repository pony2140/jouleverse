package core

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/params"
)

// TestCanTransferGasBlindSync covers the activation boundary of the transfer
// ban, the nil/zero activation case, and the per-chain rules.
func TestCanTransferGasBlindSync(t *testing.T) {
	var (
		sender  = common.HexToAddress("0x1111111111111111111111111111111111111111")
		zeroVal = types.NewTransaction(0, common.Address{}, big.NewInt(0), 21000, big.NewInt(1), nil)
		posVal  = types.NewTransaction(0, common.Address{}, big.NewInt(1), 21000, big.NewInt(1), nil)

		mainnet  = &params.ChainConfig{ChainID: big.NewInt(params.JouleverseMainnetChainID)}
		testnet  = &params.ChainConfig{ChainID: big.NewInt(params.JouleverseTestnetChainID)}
		ethLike  = &params.ChainConfig{ChainID: big.NewInt(params.EthereumMainnetChainID)}
		noConfig *params.ChainConfig
	)

	tests := []struct {
		name     string
		tx       *types.Transaction
		height   int64
		chain    *params.ChainConfig
		config   vm.Config
		expected bool
	}{
		// Mainnet boundary: blocks strictly below the activation height are not
		// checked, the activation block itself is.
		{"mainnet below activation", posVal, 2139999, mainnet, vm.Config{}, true},
		{"mainnet at activation", posVal, 2140000, mainnet, vm.Config{}, false},
		{"mainnet above activation", posVal, 2140001, mainnet, vm.Config{}, false},
		{"mainnet zero value", zeroVal, 3000000, mainnet, vm.Config{}, true},

		// Any other chain ID enforces the ban from genesis.
		{"testnet at genesis", posVal, 0, testnet, vm.Config{}, false},
		{"testnet later block", posVal, 1000, testnet, vm.Config{}, false},
		{"testnet zero value", zeroVal, 1000, testnet, vm.Config{}, true},
		{"unlisted chain from genesis", posVal, 0, &params.ChainConfig{ChainID: big.NewInt(424242)}, vm.Config{}, false},

		// Chain ID 1 and the local dev chain ID are never regulated: the
		// upstream test fixtures use them and move native tokens freely.
		{"chain 1 at genesis", posVal, 0, ethLike, vm.Config{}, true},
		{"chain 1 later block", posVal, 5000, ethLike, vm.Config{}, true},
		{"local dev chain", posVal, 0,
			&params.ChainConfig{ChainID: big.NewInt(params.LocalDevChainID)}, vm.Config{}, true},

		// A missing chain config is treated as unregulated rather than banned,
		// so that partially initialised call paths do not reject everything.
		{"nil chain config", posVal, 1000, noConfig, vm.Config{}, true},

		// An explicit override wins, which is how tests opt out of regulation.
		{"override permissive", posVal, 3000000, mainnet,
			vm.Config{OverrideRegulation: &params.TestRegulation}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("canTransferGas panicked: %v", r)
				}
			}()
			got := canTransferGas(sender, tt.tx, big.NewInt(tt.height), tt.chain, tt.config)
			if got != tt.expected {
				t.Errorf("canTransferGas(height=%d) = %v, want %v", tt.height, got, tt.expected)
			}
		})
	}
}

// TestRegulationFor documents the per-chain rule table.
func TestRegulationFor(t *testing.T) {
	mainnet := params.RegulationFor(big.NewInt(params.JouleverseMainnetChainID))
	if mainnet.ActivationHeight == nil || mainnet.ActivationHeight.Cmp(big.NewInt(params.JouleverseMainnetRegulationActivation)) != 0 {
		t.Errorf("mainnet activation height = %v, want %d", mainnet.ActivationHeight, params.JouleverseMainnetRegulationActivation)
	}
	if mainnet.Limit == nil || mainnet.Limit.Sign() != 0 {
		t.Errorf("mainnet limit = %v, want 0", mainnet.Limit)
	}

	// Ethereum mainnet and the local dev chain are never regulated.
	for _, id := range []int64{params.EthereumMainnetChainID, params.LocalDevChainID} {
		if reg := params.RegulationFor(big.NewInt(id)); reg.ActivationHeight != nil {
			t.Errorf("chain %d activation height = %v, want nil", id, reg.ActivationHeight)
		}
	}

	// Every other chain enforces the ban from genesis.
	for _, id := range []int64{params.JouleverseTestnetChainID, 999999, 424242, 31337} {
		reg := params.RegulationFor(big.NewInt(id))
		if reg.ActivationHeight == nil || reg.ActivationHeight.Sign() != 0 {
			t.Errorf("chain %d activation height = %v, want 0", id, reg.ActivationHeight)
		}
		if reg.Limit == nil || reg.Limit.Sign() != 0 {
			t.Errorf("chain %d limit = %v, want 0", id, reg.Limit)
		}
	}
}
