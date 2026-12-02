package baseapp_test

import (
	"context"
	"errors"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/baseapp/approval"
	baseapptestutil "github.com/cosmos/cosmos-sdk/baseapp/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestBaseAppRunsAnteInApprovalScope(t *testing.T) {
	issuer, verifier := approval.NewReceiptType()
	anteCalls, handled := 0, 0
	suite := NewBaseAppSuite(t, func(app *baseapp.BaseApp) {
		app.SetAnteHandler(func(ctx sdk.Context, tx sdk.Tx, _ bool) (sdk.Context, error) {
			anteCalls++
			for index, msg := range tx.GetMsgs() {
				require.True(t, issuer.Issue(ctx, msg, index), "BaseApp must establish the approval scope before ante")
			}
			return ctx, nil
		})
	})
	baseapptestutil.RegisterCounterServer(suite.baseApp.MsgServiceRouter(), mockCounterServer{incrementCounterFn: func(goCtx context.Context, msg *baseapptestutil.MsgCounter) (*baseapptestutil.MsgCreateCounterResponse, error) {
		require.True(t, approval.Require(sdk.UnwrapSDKContext(goCtx), msg, verifier))
		handled++
		return &baseapptestutil.MsgCreateCounterResponse{}, nil
	}})
	_, err := suite.baseApp.InitChain(&abci.RequestInitChain{ConsensusParams: &cmtproto.ConsensusParams{}})
	require.NoError(t, err)
	tx := newTxCounter(t, suite.txConfig, 0, 0)
	bz, err := suite.txConfig.TxEncoder()(tx)
	require.NoError(t, err)
	_, _, err = suite.baseApp.Simulate(bz)
	require.NoError(t, err)
	require.Equal(t, 1, anteCalls)
	require.Equal(t, 1, handled)
}

func TestTxMsgExecutionScope(t *testing.T) {
	for _, simulate := range []bool{false, true} {
		t.Run(map[bool]string{false: "finalize", true: "simulate"}[simulate], func(t *testing.T) {
			var retained []sdk.Context
			var requests []*baseapptestutil.MsgCounter
			ante := func(ctx sdk.Context, tx sdk.Tx, _ bool) (sdk.Context, error) {
				for _, msg := range tx.GetMsgs() {
					_, ok := baseapp.ConsumeTxMsgExecution(ctx, msg)
					require.False(t, ok, "ante must not have an execution scope")
				}
				return ctx, nil
			}
			suite := NewBaseAppSuite(t, func(app *baseapp.BaseApp) { app.SetAnteHandler(ante) })
			calls := 0
			server := mockCounterServer{incrementCounterFn: func(goCtx context.Context, msg *baseapptestutil.MsgCounter) (*baseapptestutil.MsgCreateCounterResponse, error) {
				ctx := sdk.UnwrapSDKContext(goCtx)
				copy := *msg
				_, ok := baseapp.ConsumeTxMsgExecution(ctx, &copy)
				require.False(t, ok, "identical contents must not confer execution authority")
				index, ok := baseapp.ConsumeTxMsgExecution(ctx, msg)
				require.True(t, ok, "BaseApp must provide the exact request an execution scope")
				require.Equal(t, calls, index)
				_, ok = baseapp.ConsumeTxMsgExecution(ctx, msg)
				require.False(t, ok, "a scope must be single use")
				retained = append(retained, ctx)
				requests = append(requests, msg)
				calls++
				return &baseapptestutil.MsgCreateCounterResponse{}, nil
			}}
			baseapptestutil.RegisterCounterServer(suite.baseApp.MsgServiceRouter(), server)
			_, err := suite.baseApp.InitChain(&abci.RequestInitChain{ConsensusParams: &cmtproto.ConsensusParams{}})
			require.NoError(t, err)
			builder := suite.txConfig.NewTxBuilder()
			msg := &baseapptestutil.MsgCounter{Signer: sdk.AccAddress([]byte("execution-scope-test")).String()}
			require.NoError(t, builder.SetMsgs(msg, msg))
			setTxSignature(t, builder, 0)
			bz, err := suite.txConfig.TxEncoder()(builder.GetTx())
			require.NoError(t, err)
			for attempt := range 2 {
				calls = 0
				if simulate {
					_, _, err = suite.baseApp.Simulate(bz)
				} else {
					var result *abci.ResponseFinalizeBlock
					result, err = suite.baseApp.FinalizeBlock(&abci.RequestFinalizeBlock{Height: int64(attempt + 1), Txs: [][]byte{bz}})
					require.NoError(t, err)
					require.Zero(t, result.TxResults[0].Code, result.TxResults[0].Log)
					_, err = suite.baseApp.Commit()
				}
				require.NoError(t, err)
				require.Equal(t, 2, calls)
				for i, ctx := range retained {
					_, ok := baseapp.ConsumeTxMsgExecution(ctx, requests[i])
					require.False(t, ok, "retained contexts must not retain authority")
				}
			}
		})
	}
}

// A handler that never consumes its scope must still lose it on every exit.
func TestTxMsgExecutionScopeRevocation(t *testing.T) {
	for _, exit := range []string{"return", "error", "panic"} {
		t.Run(exit, func(t *testing.T) {
			suite := NewBaseAppSuite(t)
			var retained sdk.Context
			var request sdk.Msg
			server := mockCounterServer{incrementCounterFn: func(goCtx context.Context, msg *baseapptestutil.MsgCounter) (*baseapptestutil.MsgCreateCounterResponse, error) {
				retained, request = sdk.UnwrapSDKContext(goCtx), msg
				switch exit {
				case "error":
					return nil, errors.New("handler failed")
				case "panic":
					panic("handler panicked")
				}
				return &baseapptestutil.MsgCreateCounterResponse{}, nil
			}}
			baseapptestutil.RegisterCounterServer(suite.baseApp.MsgServiceRouter(), server)
			_, err := suite.baseApp.InitChain(&abci.RequestInitChain{ConsensusParams: &cmtproto.ConsensusParams{}})
			require.NoError(t, err)
			tx := newTxCounter(t, suite.txConfig, 0, 0)
			bz, err := suite.txConfig.TxEncoder()(tx)
			require.NoError(t, err)
			_, _, err = suite.baseApp.Simulate(bz)
			if exit == "return" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
			require.NotNil(t, request, "the real handler must have run")
			_, ok := baseapp.ConsumeTxMsgExecution(retained, request)
			require.False(t, ok, "an unconsumed scope must expire on every exit")
		})
	}
}
