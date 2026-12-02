package approval_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cosmos/cosmos-sdk/baseapp/approval"
	baseapptestutil "github.com/cosmos/cosmos-sdk/baseapp/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

func TestRunMsgsRunsAnteAndDispatchesApprovedMessages(t *testing.T) {
	issuer, verifier := approval.NewReceiptType()
	msg := &baseapptestutil.MsgCounter{}
	tx := makeTx(t, msg, msg)
	anteCalls, dispatchCalls := 0, 0
	ante := func(ctx sdk.Context, tx sdk.Tx, simulate bool) (sdk.Context, error) {
		anteCalls++
		require.True(t, simulate)
		for index, msg := range tx.GetMsgs() {
			require.True(t, issuer.Issue(ctx, msg, index))
		}
		return ctx, nil
	}
	var retained sdk.Context
	_, results, err := approval.RunMsgs(sdk.Context{}.WithContext(context.Background()), tx, true, ante,
		func(ctx sdk.Context, req sdk.Msg, index int) (*sdk.Result, error) {
			require.Equal(t, dispatchCalls, index)
			require.True(t, approval.Require(ctx, req, verifier))
			retained = ctx
			dispatchCalls++
			return &sdk.Result{Data: []byte{byte(index)}}, nil
		})
	require.NoError(t, err)
	require.Equal(t, 1, anteCalls)
	require.Equal(t, 2, dispatchCalls)
	require.Len(t, results, 2)
	require.Equal(t, []byte{1}, results[1].Data)
	require.False(t, approval.Require(retained, msg, verifier))
}

func TestRunMsgsStopsOnFailuresAndSupportsAnteOnly(t *testing.T) {
	msg := &baseapptestutil.MsgCounter{}
	tx := makeTx(t, msg, msg)
	failure := errors.New("failure")
	for _, phase := range []string{"ante", "dispatch", "ante-only"} {
		t.Run(phase, func(t *testing.T) {
			anteCalls, dispatchCalls := 0, 0
			ante := func(ctx sdk.Context, _ sdk.Tx, _ bool) (sdk.Context, error) {
				anteCalls++
				if phase == "ante" {
					return ctx, failure
				}
				return ctx, nil
			}
			var dispatch approval.Dispatch
			if phase != "ante-only" {
				dispatch = func(sdk.Context, sdk.Msg, int) (*sdk.Result, error) { dispatchCalls++; return nil, failure }
			}
			_, results, err := approval.RunMsgs(sdk.Context{}.WithContext(context.Background()), tx, false, ante, dispatch)
			require.Equal(t, 1, anteCalls)
			if phase == "ante-only" {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, failure)
			}
			if phase == "dispatch" {
				require.Equal(t, 1, dispatchCalls)
			} else {
				require.Zero(t, dispatchCalls)
			}
			require.Empty(t, results, "failed loops must not expose partial results")
		})
	}
}

func TestRunMsgsClosesUnusedApprovals(t *testing.T) {
	issuer, verifier := approval.NewReceiptType()
	msg := &baseapptestutil.MsgCounter{}
	tx := makeTx(t, msg, msg)
	for _, phase := range []string{"ante-only", "dispatch-error", "dispatch-panic"} {
		t.Run(phase, func(t *testing.T) {
			var retained sdk.Context
			ante := func(ctx sdk.Context, tx sdk.Tx, _ bool) (sdk.Context, error) {
				retained = ctx
				for index, msg := range tx.GetMsgs() {
					require.True(t, issuer.Issue(ctx, msg, index))
				}
				return ctx, nil
			}
			var dispatch approval.Dispatch
			if phase != "ante-only" {
				dispatch = func(sdk.Context, sdk.Msg, int) (*sdk.Result, error) {
					if phase == "dispatch-panic" {
						panic("dispatch failed")
					}
					return nil, errors.New("dispatch failed")
				}
			}
			run := func() {
				_, _, _ = approval.RunMsgs(sdk.Context{}.WithContext(context.Background()), tx, false, ante, dispatch)
			}
			if phase == "dispatch-panic" {
				require.Panics(t, run)
			} else {
				run()
			}
			_, err := approval.RunMsg(retained, msg, 1, func(ctx sdk.Context, req sdk.Msg) (*sdk.Result, error) {
				require.False(t, approval.Require(ctx, req, verifier), "unused approvals must expire with the whole loop")
				return &sdk.Result{}, nil
			})
			require.NoError(t, err)
		})
	}
}
