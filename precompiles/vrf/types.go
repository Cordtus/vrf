package vrf

import (
	"errors"
	"fmt"

	"github.com/vexxvakan/vrf/x/vrf/types"
)

var errInvalidArgsCount = errors.New("invalid number of arguments")

// Method names for the VRF precompile ABI.
const (
	GetBeaconMethod       = "getBeacon"
	GetLatestBeaconMethod = "getLatestBeacon"
	GetParamsMethod       = "getParams"
	GetRandomWordsMethod  = "getRandomWords"
	IsEnabledMethod       = "isEnabled"
)

// Beacon represents a VRF beacon in EVM-compatible format.
type Beacon struct {
	DrandRound        uint64 `abi:"drandRound"`
	Randomness        []byte `abi:"randomness"`
	Signature         []byte `abi:"signature"`
	PreviousSignature []byte `abi:"previousSignature"`
}

// FromVrfBeacon converts a VrfBeacon to the EVM-compatible Beacon type.
func (b *Beacon) FromVrfBeacon(beacon types.VrfBeacon) *Beacon {
	b.DrandRound = beacon.DrandRound
	b.Randomness = beacon.Randomness
	b.Signature = beacon.Signature
	b.PreviousSignature = beacon.PreviousSignature
	return b
}

// VrfParams represents VRF parameters in EVM-compatible format.
type VrfParams struct {
	ChainHash           []byte `abi:"chainHash"`
	PublicKey           []byte `abi:"publicKey"`
	PeriodSeconds       uint64 `abi:"periodSeconds"`
	GenesisUnixSec      int64  `abi:"genesisUnixSec"`
	SafetyMarginSeconds uint64 `abi:"safetyMarginSeconds"`
	Enabled             bool   `abi:"enabled"`
	ReshareEpoch        uint64 `abi:"reshareEpoch"`
	SlashingGraceBlocks uint64 `abi:"slashingGraceBlocks"`
}

// FromParams converts VrfParams from the module to the EVM-compatible type.
func (p *VrfParams) FromParams(params types.VrfParams) *VrfParams {
	p.ChainHash = params.ChainHash
	p.PublicKey = params.PublicKey
	p.PeriodSeconds = params.PeriodSeconds
	p.GenesisUnixSec = params.GenesisUnixSec
	p.SafetyMarginSeconds = params.SafetyMarginSeconds
	p.Enabled = params.Enabled
	p.ReshareEpoch = params.ReshareEpoch
	p.SlashingGraceBlocks = params.SlashingGraceBlocks
	return p
}

// ParseRandomWordsArgs parses the arguments for the getRandomWords call.
func ParseRandomWordsArgs(args []any) (uint32, []byte, error) {
	if len(args) != 2 {
		return 0, nil, fmt.Errorf("%w: expected 2, got %d", errInvalidArgsCount, len(args))
	}

	count, ok := args[0].(uint32)
	if !ok {
		return 0, nil, fmt.Errorf("%w: count must be uint32", ErrInvalidArgType)
	}

	userSeed, ok := args[1].([]byte)
	if !ok {
		return 0, nil, fmt.Errorf("%w: userSeed must be bytes", ErrInvalidArgType)
	}

	return count, userSeed, nil
}
