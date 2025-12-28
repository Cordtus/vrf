package vrf

import "errors"

// Error constants for VRF precompile operations.
var (
	// ErrUnknownMethod is returned when an unknown method is called.
	ErrUnknownMethod = errors.New("unknown method")

	// ErrInvalidArgType is returned when an argument has the wrong type.
	ErrInvalidArgType = errors.New("invalid argument type")

	// ErrVRFDisabled is returned when VRF is disabled.
	ErrVRFDisabled = errors.New("VRF is disabled")

	// ErrNoBeacon is returned when no beacon is available.
	ErrNoBeacon = errors.New("no beacon available")

	// ErrInvalidCount is returned when the count is invalid.
	ErrInvalidCount = errors.New("invalid count: must be > 0 and <= 256")
)
