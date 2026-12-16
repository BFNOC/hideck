package ipsec

import (
	"errors"
	"fmt"
)

// setListenSocketOptions leaves the listener unshared and reports device
// binding as unsupported. Winsock has no SO_REUSEPORT, and its SO_REUSEADDR
// lets another socket forcibly bind the same port, after which delivery is
// indeterminate, so it is not used as a stand-in; a second bind on the port
// fails with the system error instead.
func setListenSocketOptions(_ uintptr, bindToDevice string) error {
	if bindToDevice != "" {
		return fmt.Errorf("SO_BINDTODEVICE %q is not supported on windows: %w", bindToDevice, errors.ErrUnsupported)
	}
	return nil
}
