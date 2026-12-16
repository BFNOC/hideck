package ipsec

import (
	"errors"
	"fmt"
)

// Variant B (scratch): leave the listener unshared. Winsock has no
// SO_REUSEPORT, and SO_REUSEADDR would let another socket forcibly bind the
// same port, so a second bind on the port fails with the system error. Device
// binding is reported as unsupported.
func setListenSocketOptions(_ uintptr, bindToDevice string) error {
	if bindToDevice != "" {
		return fmt.Errorf("SO_BINDTODEVICE %q is not supported on windows: %w", bindToDevice, errors.ErrUnsupported)
	}
	return nil
}
