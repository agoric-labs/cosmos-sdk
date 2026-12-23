package simapp

import (
	clienthelpers "cosmossdk.io/client/v2/helpers"

	"github.com/cosmos/cosmos-sdk/testutil/simapphome"
)

// DefaultNodeHome is the default home directory for the application daemon.
var DefaultNodeHome = defaultNodeHome()

func defaultNodeHome() string {
	home, err := clienthelpers.GetNodeHomeDirectoryWithFallback(".simapp", simapphome.InTest)
	if err != nil {
		panic(err)
	}
	return home
}
