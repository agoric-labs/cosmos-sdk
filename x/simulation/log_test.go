package simulation

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSimulationLogPathInTest(t *testing.T) {
	wantDir, err := filepath.Abs("../../build/.simapp/simulations")
	require.NoError(t, err)

	file := createLogFile(1)
	require.NoError(t, file.Close())
	require.Equal(t, wantDir, filepath.Dir(file.Name()))
}
