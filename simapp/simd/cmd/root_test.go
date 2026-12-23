package cmd_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"cosmossdk.io/simapp"
	"cosmossdk.io/simapp/simd/cmd"

	"github.com/cosmos/cosmos-sdk/client/flags"
	svrcmd "github.com/cosmos/cosmos-sdk/server/cmd"
	"github.com/cosmos/cosmos-sdk/testutil/simapphome"
)

func TestInitCmd(t *testing.T) {
	checkoutHome, err := simapphome.InTest()
	require.NoError(t, err)
	require.NotEmpty(t, checkoutHome)
	home, err := os.MkdirTemp(checkoutHome, "init-cmd-")
	require.NoError(t, err)

	rootCmd := cmd.NewRootCmd()
	rootCmd.SetArgs([]string{
		"init",
		"simapp-test",
		"--" + flags.FlagHome, home,
	})

	require.NoError(t, svrcmd.Execute(rootCmd, "", simapp.DefaultNodeHome))
	require.FileExists(t, filepath.Join(home, "config", "genesis.json"))
}

func TestHomeFlagRegistration(t *testing.T) {
	homeDir := "/tmp/foo"

	rootCmd := cmd.NewRootCmd()
	rootCmd.SetArgs([]string{
		"query",
		fmt.Sprintf("--%s", flags.FlagHome),
		homeDir,
	})

	require.NoError(t, svrcmd.Execute(rootCmd, "", simapp.DefaultNodeHome))

	result, err := rootCmd.Flags().GetString(flags.FlagHome)
	require.NoError(t, err)
	require.Equal(t, result, homeDir)
}
