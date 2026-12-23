package server

import (
	"io"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtcfg "github.com/cometbft/cometbft/config"
	cmtjson "github.com/cometbft/cometbft/libs/json"
	pvm "github.com/cometbft/cometbft/privval"
	sm "github.com/cometbft/cometbft/state"
	"github.com/cometbft/cometbft/store"
	cmttypes "github.com/cometbft/cometbft/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"

	"cosmossdk.io/log"

	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	genutiltypes "github.com/cosmos/cosmos-sdk/x/genutil/types"
)

func TestTestnetifyStartsLocalABCI(t *testing.T) {
	cfg := cmtcfg.DefaultConfig().SetRoot(t.TempDir())
	cmtcfg.EnsureRoot(cfg.RootDir)
	validator := pvm.LoadOrGenFilePV(cfg.PrivValidatorKeyFile(), cfg.PrivValidatorStateFile())
	key, err := validator.GetPubKey()
	require.NoError(t, err)

	genesis := genutiltypes.NewAppGenesisWithVersion("original-chain", nil)
	genesis.Consensus.Validators = []cmttypes.GenesisValidator{{PubKey: key, Power: 1}}
	require.NoError(t, genesis.ValidateAndComplete())
	require.NoError(t, genesis.SaveAs(cfg.GenesisFile()))
	genDoc, err := genesis.ToGenesisDoc()
	require.NoError(t, err)
	state, err := sm.MakeGenesisState(genDoc)
	require.NoError(t, err)

	// Seed a running chain with a last commit and a seen commit for testnetify to replace.
	blockDB, err := cmtcfg.DefaultDBProvider(&cmtcfg.DBContext{ID: "blockstore", Config: cfg})
	require.NoError(t, err)
	blockStore := store.NewBlockStore(blockDB)
	commit := &cmttypes.Commit{}
	state.LastValidators = state.Validators
	for height := int64(1); height <= 2; height++ {
		block, err := state.MakeBlock(height, nil, commit, nil, key.Address())
		require.NoError(t, err)
		parts, err := block.MakePartSet(cmttypes.BlockPartSizeBytes)
		require.NoError(t, err)
		commit = &cmttypes.Commit{
			Height:  height,
			BlockID: cmttypes.BlockID{Hash: block.Hash(), PartSetHeader: parts.Header()},
			Signatures: []cmttypes.CommitSig{{
				BlockIDFlag:      cmttypes.BlockIDFlagCommit,
				ValidatorAddress: key.Address(),
				Timestamp:        block.Time,
				Signature:        []byte{1},
			}},
		}
		blockStore.SaveBlock(block, parts, commit)
		state.LastBlockID = commit.BlockID
		state.LastBlockHeight = height
		state.LastBlockTime = block.Time
	}
	require.NoError(t, blockStore.Close())

	stateDB, err := cmtcfg.DefaultDBProvider(&cmtcfg.DBContext{ID: "state", Config: cfg})
	require.NoError(t, err)
	stateStore := sm.NewStore(stateDB, sm.StoreOptions{})
	require.NoError(t, stateStore.Save(state))
	genesisBytes, err := cmtjson.Marshal(genDoc)
	require.NoError(t, err)
	require.NoError(t, stateDB.SetSync([]byte("genesisDoc"), genesisBytes))
	require.NoError(t, stateDB.Close())

	ctx := NewContext(viper.New(), cfg, log.NewNopLogger())
	const testnetChainID = "local-testnet"
	ctx.Viper.Set(KeyNewChainID, testnetChainID)
	app := &testnetifyInfoApp{height: state.LastBlockHeight}
	db := dbm.NewMemDB()
	defer db.Close()

	got, err := testnetify(ctx, func(log.Logger, dbm.DB, io.Writer, servertypes.AppOptions) servertypes.Application {
		return app
	}, db, nil)
	require.NoError(t, err)
	require.Same(t, app, got)
	require.True(t, app.queried)

	converted, err := genutiltypes.AppGenesisFromFile(cfg.GenesisFile())
	require.NoError(t, err)
	require.Equal(t, testnetChainID, converted.ChainID)
}

type testnetifyInfoApp struct {
	servertypes.Application
	height  int64
	queried bool
}

func (app *testnetifyInfoApp) Info(*abci.RequestInfo) (*abci.ResponseInfo, error) {
	app.queried = true
	return &abci.ResponseInfo{LastBlockHeight: app.height}, nil
}
