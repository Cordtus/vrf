// Package vrf implements the EVM precompile for the x/vrf module.
// It exposes VRF beacon data and random word generation to EVM contracts.
package vrf

import (
	"bytes"
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/vm"

	_ "embed"

	cmn "github.com/cosmos/evm/precompiles/common"

	storetypes "cosmossdk.io/store/types"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/vexxvakan/vrf/x/vrf/types"
)

const (
	// PrecompileAddress is the EVM address for the VRF precompile.
	// This should be registered in the EVM module's precompile list.
	PrecompileAddress = "0x0000000000000000000000000000000000000900"

	// GasGetBeacon is the gas cost for the getBeacon query.
	GasGetBeacon = 2_500

	// GasGetLatestBeacon is the gas cost for the getLatestBeacon query.
	GasGetLatestBeacon = 2_500

	// GasGetParams is the gas cost for the getParams query.
	GasGetParams = 2_000

	// GasGetRandomWordsBase is the base gas cost for getRandomWords.
	GasGetRandomWordsBase = 3_000

	// GasGetRandomWordsPerWord is the additional gas per word requested.
	GasGetRandomWordsPerWord = 500

	// GasIsEnabled is the gas cost for the isEnabled query.
	GasIsEnabled = 1_000
)

var _ vm.PrecompiledContract = &Precompile{}

var (
	//go:embed abi.json
	abiJSON []byte

	// ABI is the parsed ABI for the VRF precompile.
	ABI abi.ABI
)

func init() {
	var err error
	ABI, err = abi.JSON(bytes.NewReader(abiJSON))
	if err != nil {
		panic(fmt.Errorf("failed to parse VRF precompile ABI: %w", err))
	}
}

// VRFKeeper defines the interface for the VRF module keeper methods
// required by the precompile.
type VRFKeeper interface {
	GetParams(ctx context.Context) (types.VrfParams, error)
	GetLatestBeacon(ctx context.Context) (types.VrfBeacon, error)
	GetBeacon(ctx context.Context) (types.VrfBeacon, error)
	ExpandRandomness(ctx context.Context, count uint32, userSeed []byte) (types.VrfBeacon, [][]byte, error)
}

// Precompile implements the VRF precompiled contract for EVM.
type Precompile struct {
	cmn.Precompile
	abi.ABI
	vrfKeeper VRFKeeper
}

// NewPrecompile creates a new VRF precompile instance.
func NewPrecompile(vrfKeeper VRFKeeper) *Precompile {
	return &Precompile{
		Precompile: cmn.Precompile{
			KvGasConfig:          storetypes.GasConfig{},
			TransientKVGasConfig: storetypes.GasConfig{},
			ContractAddress:      common.HexToAddress(PrecompileAddress),
		},
		ABI:       ABI,
		vrfKeeper: vrfKeeper,
	}
}

// RequiredGas calculates the gas required for the precompile call.
func (p *Precompile) RequiredGas(input []byte) uint64 {
	if len(input) < 4 {
		return 0
	}

	methodID := input[:4]
	method, err := p.MethodById(methodID)
	if err != nil {
		return 0
	}

	switch method.Name {
	case GetBeaconMethod:
		return GasGetBeacon
	case GetLatestBeaconMethod:
		return GasGetLatestBeacon
	case GetParamsMethod:
		return GasGetParams
	case GetRandomWordsMethod:
		// Parse count from input to calculate gas
		if len(input) >= 36 {
			args, err := method.Inputs.Unpack(input[4:])
			if err == nil && len(args) > 0 {
				if count, ok := args[0].(uint32); ok {
					return GasGetRandomWordsBase + (uint64(count) * GasGetRandomWordsPerWord)
				}
			}
		}
		return GasGetRandomWordsBase
	case IsEnabledMethod:
		return GasIsEnabled
	default:
		return 0
	}
}

// Run executes the precompiled contract using the cosmos/evm native action pattern.
func (p *Precompile) Run(evm *vm.EVM, contract *vm.Contract, _ bool) ([]byte, error) {
	return p.RunNativeAction(evm, contract, func(ctx sdk.Context) ([]byte, error) {
		return p.Execute(ctx, contract)
	})
}

// IsTransaction returns false since all VRF precompile methods are queries.
func (*Precompile) IsTransaction(_ *abi.Method) bool {
	return false
}

// Execute dispatches to the appropriate method handler.
func (p *Precompile) Execute(ctx sdk.Context, contract *vm.Contract) ([]byte, error) {
	method, args, err := cmn.SetupABI(p.ABI, contract, true, p.IsTransaction)
	if err != nil {
		return nil, err
	}

	switch method.Name {
	case GetBeaconMethod:
		return p.getBeacon(ctx, method)
	case GetLatestBeaconMethod:
		return p.getLatestBeacon(ctx, method)
	case GetParamsMethod:
		return p.getParams(ctx, method)
	case GetRandomWordsMethod:
		return p.getRandomWords(ctx, method, args)
	case IsEnabledMethod:
		return p.isEnabled(ctx, method)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownMethod, method.Name)
	}
}
