package ipsec

import (
	"errors"
	"fmt"
)

// setListenSocketOptions reports port reuse and device binding as unsupported.
// Winsock has no SO_REUSEPORT, and its SO_REUSEADDR lets another socket
// forcibly bind the same port, after which delivery is indeterminate, so it is
// not used as a stand-in.
func setListenSocketOptions(_ uintptr, bindToDevice string) error {
	err := fmt.Errorf("SO_REUSEPORT is not supported on windows: %w", errors.ErrUnsupported)
	if bindToDevice != "" {
		err = fmt.Errorf("%w; SO_BINDTODEVICE %q is not supported on windows: %w", err, bindToDevice, errors.ErrUnsupported)
	}
	return err
}
