package approval_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cosmos/cosmos-sdk/baseapp/approval"
	baseapptestutil "github.com/cosmos/cosmos-sdk/baseapp/testutil"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/tx"
	authtx "github.com/cosmos/cosmos-sdk/x/auth/tx"
	"github.com/stretchr/testify/require"
)

func makeTx(t *testing.T, msgs ...sdk.Msg) sdk.Tx {
	t.Helper()
	anys := make([]*codectypes.Any, len(msgs))
	for i, msg := range msgs {
		var err error
		anys[i], err = codectypes.NewAnyWithValue(msg)
		require.NoError(t, err)
	}
	return authtx.WrapTx(&tx.Tx{Body: &tx.TxBody{Messages: anys}}).GetTx()
}

func TestMultipleReceiptTypes(t *testing.T) {
	a, va := approval.NewReceiptType()
	b, vb := approval.NewReceiptType()
	_, unrelated := approval.NewReceiptType()
	msg := &baseapptestutil.MsgCounter{}
	ctx := sdk.Context{}.WithContext(context.Background())
	for _, both := range []bool{false, true} {
		handler := approval.DecorateAnteHandler(func(ctx sdk.Context, tx sdk.Tx, _ bool) (sdk.Context, error) {
			copy := *msg
			require.False(t, a.Issue(ctx, &copy, 0))
			require.False(t, a.Issue(ctx, msg, -1))
			require.False(t, a.Issue(ctx, msg, 1))
			require.False(t, new(approval.Issuer).Issue(ctx, msg, 0))
			require.True(t, a.Issue(ctx, msg, 0))
			if both {
				require.True(t, b.Issue(ctx, msg, 0))
			}
			require.False(t, approval.Require(ctx, msg, va), "ante cannot execute its approval")
			return ctx, nil
		})
		approved, err := handler(ctx, makeTx(t, msg), false)
		require.NoError(t, err)
		require.False(t, b.Issue(approved, msg, 0), "sealed approvals are immutable")
		_, err = approval.RunMsg(approved, msg, 0, func(ctx sdk.Context, req sdk.Msg) (*sdk.Result, error) {
			copy := *msg
			require.False(t, approval.Require(ctx, &copy, va))
			require.False(t, approval.Require(ctx, req, unrelated))
			require.False(t, approval.Require(ctx, req, va, nil))
			require.False(t, approval.Require(ctx, req, new(approval.Verifier)))
			require.Equal(t, both, approval.Require(ctx, req, va, vb))
			if !both {
				require.True(t, approval.Require(ctx, req, va), "failure must consume none")
			}
			require.False(t, approval.Require(ctx, req, va), "a message occurrence executes only once")
			return &sdk.Result{}, nil
		})
		require.NoError(t, err)
	}
}

type admissionCheck func(sdk.Context, sdk.Tx, bool) (sdk.Context, error)

func (check admissionCheck) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	ctx, err := check(ctx, tx, simulate)
	if err != nil {
		return ctx, err
	}
	return next(ctx, tx, simulate)
}

func TestNestedScopesShareTypesButRequireFreshReceipts(t *testing.T) {
	issuer, verifier := approval.NewReceiptType()
	msg := &baseapptestutil.MsgCounter{}
	tx := makeTx(t, msg, msg)
	checks := 0
	shared := issuer.Decorate(admissionCheck(func(ctx sdk.Context, tx sdk.Tx, _ bool) (sdk.Context, error) {
		checks++
		return ctx, nil
	}), nil)
	ante := approval.DecorateAnteHandler(sdk.ChainAnteDecorators(shared))
	parent, err := ante(sdk.Context{}.WithContext(context.Background()), tx, false)
	require.NoError(t, err)
	_, err = approval.RunMsg(parent, msg, 0, func(ctx sdk.Context, req sdk.Msg) (*sdk.Result, error) {
		require.True(t, approval.Require(ctx, req, verifier))
		_, err := approval.RunMsg(ctx, msg, 1, func(ctx sdk.Context, req sdk.Msg) (*sdk.Result, error) {
			require.False(t, approval.Require(ctx, req, verifier), "a child cannot borrow the unused parent sibling's receipt")
			return &sdk.Result{}, nil
		})
		require.NoError(t, err)
		child, err := ante(ctx, makeTx(t, msg), false)
		require.NoError(t, err)
		require.False(t, approval.Require(child, msg, verifier), "ante alone does not establish dispatch")
		_, err = approval.RunMsg(child, msg, 0, func(ctx sdk.Context, req sdk.Msg) (*sdk.Result, error) {
			require.True(t, approval.Require(ctx, req, verifier))
			return &sdk.Result{}, nil
		})
		return &sdk.Result{}, err
	})
	require.NoError(t, err)
	_, err = approval.RunMsg(parent, msg, 1, func(ctx sdk.Context, req sdk.Msg) (*sdk.Result, error) {
		require.True(t, approval.Require(ctx, req, verifier), "child approval must not consume the parent's sibling")
		return &sdk.Result{}, nil
	})
	require.NoError(t, err)
	require.Equal(t, 2, checks)
}

func TestScopeLifetime(t *testing.T) {
	issuer, verifier := approval.NewReceiptType()
	msg := &baseapptestutil.MsgCounter{}
	for _, exit := range []string{"success", "ante-error", "ante-panic", "handler-error", "handler-panic"} {
		t.Run(exit, func(t *testing.T) {
			var retained sdk.Context
			ante := approval.DecorateAnteHandler(func(ctx sdk.Context, _ sdk.Tx, _ bool) (sdk.Context, error) {
				retained = ctx
				require.True(t, issuer.Issue(ctx, msg, 0))
				if exit == "ante-error" {
					return ctx, errors.New("ante failed")
				}
				if exit == "ante-panic" {
					panic("ante failed")
				}
				return ctx, nil
			})
			if exit == "ante-panic" {
				require.Panics(t, func() { _, _ = ante(sdk.Context{}.WithContext(context.Background()), makeTx(t, msg), false) })
			} else {
				ctx, err := ante(sdk.Context{}.WithContext(context.Background()), makeTx(t, msg), false)
				if exit == "ante-error" {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
				}
				run := func() {
					_, _ = approval.RunMsg(ctx, msg, 0, func(ctx sdk.Context, _ sdk.Msg) (*sdk.Result, error) {
						retained = ctx
						if exit == "ante-error" {
							require.False(t, approval.Require(ctx, msg, verifier))
						}
						if exit == "handler-error" {
							return nil, errors.New("handler failed")
						}
						if exit == "handler-panic" {
							panic("handler failed")
						}
						return &sdk.Result{}, nil
					})
				}
				if exit == "handler-panic" {
					require.Panics(t, run)
				} else {
					run()
				}
			}
			require.False(t, approval.Require(retained, msg, verifier), "even unused receipts expire with dispatch")
			require.False(t, issuer.Issue(retained, msg, 0), "ante issuance must close even on failure")
		})
	}
}

func TestPendingChildApprovalExpiresWithParentDispatch(t *testing.T) {
	issuer, verifier := approval.NewReceiptType()
	msg := &baseapptestutil.MsgCounter{}
	ante := approval.DecorateAnteHandler(func(ctx sdk.Context, tx sdk.Tx, _ bool) (sdk.Context, error) {
		for i, msg := range tx.GetMsgs() {
			require.True(t, issuer.Issue(ctx, msg, i))
		}
		return ctx, nil
	})
	parent, err := ante(sdk.Context{}.WithContext(context.Background()), makeTx(t, msg), false)
	require.NoError(t, err)
	var pendingChild sdk.Context
	_, err = approval.RunMsg(parent, msg, 0, func(ctx sdk.Context, _ sdk.Msg) (*sdk.Result, error) {
		var err error
		pendingChild, err = ante(ctx, makeTx(t, msg), false)
		return &sdk.Result{}, err
	})
	require.NoError(t, err)
	_, err = approval.RunMsg(pendingChild, msg, 0, func(ctx sdk.Context, _ sdk.Msg) (*sdk.Result, error) {
		require.False(t, approval.Require(ctx, msg, verifier), "a pending child must not outlive its parent dispatch")
		return &sdk.Result{}, nil
	})
	require.NoError(t, err)
}
