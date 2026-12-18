package legacybech32

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/crypto/hd"
	"github.com/cosmos/cosmos-sdk/testutil/testdata"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestBeach32ifPbKey(t *testing.T) {
	require := require.New(t)
	path := hd.NewFundraiserParams(0, sdk.CoinType, 0)
	key, err := hd.Secp256k1.Derive()(testdata.TestMnemonic, "", path.String())
	require.NoError(err)
	pubKey := hd.Secp256k1.Generate()(key).PubKey()

	pubKeyAddr, err := MarshalPubKey(AccPK, pubKey)
	require.NoError(err)
	require.Equal("cosmospub1addwnpepqd87l8xhcnrrtzxnkql7k55ph8fr9jarf4hn6udwukfprlalu8lgw0urza0", pubKeyAddr)
}
