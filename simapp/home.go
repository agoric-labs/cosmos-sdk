package simapp

import (
	clienthelpers "cosmossdk.io/client/v2/helpers"

	"github.com/cosmos/cosmos-sdk/testutil/simapphome"
)

// DefaultNodeHome is the default home directory for the application daemon.
var DefaultNodeHome = defaultNodeHome()

func defaultNodeHome() string {
	home, err := simapphome.InTest()
	if err != nil {
		panic(err)
	}
	if home != "" {
		return home
	}

	home, err = clienthelpers.GetNodeHomeDirectory(".simapp")
	if err != nil {
		panic(err)
	}
	return home
}
