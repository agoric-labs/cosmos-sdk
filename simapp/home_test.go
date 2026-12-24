package simapp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultNodeHomePrecedence(t *testing.T) {
	originalArgs := os.Args
	t.Cleanup(func() { os.Args = originalArgs })

	checkoutHome, err := filepath.Abs("../build/.simapp")
	require.NoError(t, err)
	envHome := filepath.Join(t.TempDir(), "node-home")
	flagHome := filepath.Join(t.TempDir(), "flag-home")

	t.Run("flag overrides environment", func(t *testing.T) {
		os.Args = []string{"simd", "--home", flagHome}
		t.Setenv("NODE_HOME", envHome)
		require.Equal(t, flagHome, defaultNodeHome())
	})

	t.Run("environment overrides checkout", func(t *testing.T) {
		os.Args = []string{"simd"}
		t.Setenv("NODE_HOME", envHome)
		require.Equal(t, envHome, defaultNodeHome())
	})

	t.Run("checkout fallback", func(t *testing.T) {
		os.Args = []string{"simd"}
		t.Setenv("NODE_HOME", "")
		require.Equal(t, checkoutHome, defaultNodeHome())
		require.DirExists(t, checkoutHome)
	})
}
