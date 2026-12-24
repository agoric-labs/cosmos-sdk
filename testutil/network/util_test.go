package network

import (
	"net"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPortReservations(t *testing.T) {
	ports := make(portReservations)
	t.Cleanup(func() {
		for address := range ports {
			ports.release(address)
		}
	})

	first, err := ports.reserve("tcp://")
	require.NoError(t, err)
	second, err := ports.reserve("")
	require.NoError(t, err)
	firstAddress := strings.TrimPrefix(first, "tcp://")
	require.NotEqual(t, firstAddress, second)

	competing, err := net.Listen("tcp4", firstAddress)
	if competing != nil {
		t.Cleanup(func() { _ = competing.Close() })
	}
	require.ErrorIs(t, err, syscall.EADDRINUSE)

	ports.release(first)
	require.NotContains(t, ports, first)
	require.Contains(t, ports, second)
}

func TestNewReleasesLockOnSetupError(t *testing.T) {
	cfg := Config{NumValidators: 1, APIAddress: "tcp://%"}
	_, err := New(t, t.TempDir(), cfg)
	require.Error(t, err)
	require.True(t, lock.TryLock(), "failed network startup must release the lock")
	lock.Unlock()
}
