package ipsec

import (
	"errors"
	"strings"
	"testing"
)

func TestSocketManagerReportsUnsupportedOptionsOnWindows(t *testing.T) {
	_, err := NewSocketManager("reuse", "127.0.0.1:0", "127.0.0.1:4500", "")
	if !errors.Is(err, errors.ErrUnsupported) || !strings.Contains(err.Error(), "SO_REUSEPORT") ||
		strings.Contains(err.Error(), "SO_BINDTODEVICE") {
		t.Fatalf("listener without device: err = %v", err)
	}
	_, err = NewSocketManagerWithOptions("bind", "127.0.0.1:0", "127.0.0.1:4500", "",
		SocketOptions{BindToDevice: "wwan0"})
	if !errors.Is(err, errors.ErrUnsupported) || !strings.Contains(err.Error(), "SO_REUSEPORT") ||
		!strings.Contains(err.Error(), `SO_BINDTODEVICE "wwan0"`) {
		t.Fatalf("listener bound to wwan0: err = %v", err)
	}
}
