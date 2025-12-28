package vrf

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vexxvakan/vrf/x/vrf/types"
)

func TestABIParsing(t *testing.T) {
	// Verify ABI was parsed correctly
	require.NotNil(t, ABI)

	// Check all expected methods exist
	methods := []string{
		GetBeaconMethod,
		GetLatestBeaconMethod,
		GetParamsMethod,
		GetRandomWordsMethod,
		IsEnabledMethod,
	}

	for _, name := range methods {
		method, exists := ABI.Methods[name]
		require.True(t, exists, "method %s should exist", name)
		require.Equal(t, name, method.Name)
	}
}

func TestRequiredGas(t *testing.T) {
	precompile := NewPrecompile(nil)

	tests := []struct {
		name     string
		method   string
		expected uint64
	}{
		{
			name:     "getBeacon",
			method:   GetBeaconMethod,
			expected: GasGetBeacon,
		},
		{
			name:     "getLatestBeacon",
			method:   GetLatestBeaconMethod,
			expected: GasGetLatestBeacon,
		},
		{
			name:     "getParams",
			method:   GetParamsMethod,
			expected: GasGetParams,
		},
		{
			name:     "isEnabled",
			method:   IsEnabledMethod,
			expected: GasIsEnabled,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			method := ABI.Methods[tc.method]
			input := method.ID
			gas := precompile.RequiredGas(input)
			require.Equal(t, tc.expected, gas)
		})
	}
}

func TestRequiredGasRandomWords(t *testing.T) {
	precompile := NewPrecompile(nil)

	method := ABI.Methods[GetRandomWordsMethod]

	// Pack arguments: count=10, userSeed=empty
	input, err := method.Inputs.Pack(uint32(10), []byte{})
	require.NoError(t, err)

	fullInput := make([]byte, 0, len(method.ID)+len(input))
	fullInput = append(fullInput, method.ID...)
	fullInput = append(fullInput, input...)
	gas := precompile.RequiredGas(fullInput)

	expectedGas := uint64(GasGetRandomWordsBase + (10 * GasGetRandomWordsPerWord))
	require.Equal(t, expectedGas, gas)
}

func TestRequiredGasInvalidInput(t *testing.T) {
	precompile := NewPrecompile(nil)

	// Empty input
	gas := precompile.RequiredGas([]byte{})
	require.Equal(t, uint64(0), gas)

	// Too short input
	gas = precompile.RequiredGas([]byte{0x01, 0x02})
	require.Equal(t, uint64(0), gas)

	// Invalid method ID
	gas = precompile.RequiredGas([]byte{0xff, 0xff, 0xff, 0xff})
	require.Equal(t, uint64(0), gas)
}

func TestIsTransaction(t *testing.T) {
	precompile := NewPrecompile(nil)

	// All VRF methods are view-only
	for name := range ABI.Methods {
		method := ABI.Methods[name]
		require.False(t, precompile.IsTransaction(&method), "method %s should not be a transaction", name)
	}
}

func TestAddress(t *testing.T) {
	precompile := NewPrecompile(nil)
	addr := precompile.Address()
	require.Equal(t, PrecompileAddress, addr.Hex())
}

func TestBeaconFromVrfBeacon(t *testing.T) {
	vrfBeacon := types.VrfBeacon{
		DrandRound:        12345,
		Randomness:        []byte("randomness-data"),
		Signature:         []byte("signature-data"),
		PreviousSignature: []byte("prev-signature"),
	}

	beacon := new(Beacon).FromVrfBeacon(vrfBeacon)

	require.Equal(t, vrfBeacon.DrandRound, beacon.DrandRound)
	require.Equal(t, vrfBeacon.Randomness, beacon.Randomness)
	require.Equal(t, vrfBeacon.Signature, beacon.Signature)
	require.Equal(t, vrfBeacon.PreviousSignature, beacon.PreviousSignature)
}

func TestVrfParamsFromParams(t *testing.T) {
	moduleParams := types.VrfParams{
		ChainHash:           []byte("chain-hash"),
		PublicKey:           []byte("public-key"),
		PeriodSeconds:       30,
		GenesisUnixSec:      1700000000,
		SafetyMarginSeconds: 5,
		Enabled:             true,
		ReshareEpoch:        1,
		SlashingGraceBlocks: 100,
	}

	params := new(VrfParams).FromParams(moduleParams)

	require.Equal(t, moduleParams.ChainHash, params.ChainHash)
	require.Equal(t, moduleParams.PublicKey, params.PublicKey)
	require.Equal(t, moduleParams.PeriodSeconds, params.PeriodSeconds)
	require.Equal(t, moduleParams.GenesisUnixSec, params.GenesisUnixSec)
	require.Equal(t, moduleParams.SafetyMarginSeconds, params.SafetyMarginSeconds)
	require.Equal(t, moduleParams.Enabled, params.Enabled)
	require.Equal(t, moduleParams.ReshareEpoch, params.ReshareEpoch)
	require.Equal(t, moduleParams.SlashingGraceBlocks, params.SlashingGraceBlocks)
}

func TestParseRandomWordsArgs(t *testing.T) {
	tests := []struct {
		name        string
		args        []any
		wantCount   uint32
		wantSeed    []byte
		expectError bool
	}{
		{
			name:        "valid args",
			args:        []any{uint32(10), []byte("seed")},
			wantCount:   10,
			wantSeed:    []byte("seed"),
			expectError: false,
		},
		{
			name:        "empty seed",
			args:        []any{uint32(5), []byte{}},
			wantCount:   5,
			wantSeed:    []byte{},
			expectError: false,
		},
		{
			name:        "wrong number of args",
			args:        []any{uint32(10)},
			expectError: true,
		},
		{
			name:        "wrong count type",
			args:        []any{int(10), []byte("seed")},
			expectError: true,
		},
		{
			name:        "wrong seed type",
			args:        []any{uint32(10), "seed"},
			expectError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			count, seed, err := ParseRandomWordsArgs(tc.args)
			if tc.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.wantCount, count)
				require.Equal(t, tc.wantSeed, seed)
			}
		})
	}
}

func TestMethodConstants(t *testing.T) {
	// Verify method constants match ABI method names
	require.Equal(t, "getBeacon", GetBeaconMethod)
	require.Equal(t, "getLatestBeacon", GetLatestBeaconMethod)
	require.Equal(t, "getParams", GetParamsMethod)
	require.Equal(t, "getRandomWords", GetRandomWordsMethod)
	require.Equal(t, "isEnabled", IsEnabledMethod)
}
