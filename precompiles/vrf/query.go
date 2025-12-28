package vrf

import (
	"github.com/ethereum/go-ethereum/accounts/abi"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// getBeacon handles the getBeacon query.
// Returns the current beacon (respects VRF enabled check).
func (p *Precompile) getBeacon(ctx sdk.Context, method *abi.Method) ([]byte, error) {
	beacon, err := p.vrfKeeper.GetBeacon(ctx)
	if err != nil {
		return nil, err
	}

	out := new(Beacon).FromVrfBeacon(beacon)
	return method.Outputs.Pack(out)
}

// getLatestBeacon handles the getLatestBeacon query.
// Returns the latest beacon regardless of VRF enabled status.
func (p *Precompile) getLatestBeacon(ctx sdk.Context, method *abi.Method) ([]byte, error) {
	beacon, err := p.vrfKeeper.GetLatestBeacon(ctx)
	if err != nil {
		return nil, err
	}

	out := new(Beacon).FromVrfBeacon(beacon)
	return method.Outputs.Pack(out)
}

// getParams handles the getParams query.
// Returns the current VRF module parameters.
func (p *Precompile) getParams(ctx sdk.Context, method *abi.Method) ([]byte, error) {
	params, err := p.vrfKeeper.GetParams(ctx)
	if err != nil {
		return nil, err
	}

	out := new(VrfParams).FromParams(params)
	return method.Outputs.Pack(out)
}

// getRandomWords handles the getRandomWords query.
// Derives N random words from the current beacon using deterministic expansion.
func (p *Precompile) getRandomWords(ctx sdk.Context, method *abi.Method, args []any) ([]byte, error) {
	count, userSeed, err := ParseRandomWordsArgs(args)
	if err != nil {
		return nil, err
	}

	if count == 0 || count > 256 {
		return nil, ErrInvalidCount
	}

	beacon, words, err := p.vrfKeeper.ExpandRandomness(ctx, count, userSeed)
	if err != nil {
		return nil, err
	}

	// Convert [][]byte to [][32]byte for Solidity bytes32[] compatibility
	fixedWords := make([][32]byte, len(words))
	for i, word := range words {
		if len(word) == 32 {
			copy(fixedWords[i][:], word)
		}
	}

	return method.Outputs.Pack(beacon.DrandRound, beacon.Randomness, fixedWords)
}

// isEnabled handles the isEnabled query.
// Returns whether VRF is currently enabled.
func (p *Precompile) isEnabled(ctx sdk.Context, method *abi.Method) ([]byte, error) {
	params, err := p.vrfKeeper.GetParams(ctx)
	if err != nil {
		return nil, err
	}

	return method.Outputs.Pack(params.Enabled)
}
