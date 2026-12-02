package keeper_test

import (
	"context"

	"github.com/cosmos/cosmos-sdk/baseapp/approval"
	baseapptestutil "github.com/cosmos/cosmos-sdk/baseapp/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/x/authz"
)

func (s *TestSuite) TestExecRunsConfiguredAnteAfterAuthorization() {
	issuer, verifier := approval.NewReceiptType()
	anteCalls, dispatchCalls := 0, 0
	k := s.authzKeeper.WithAnteHandler(func(ctx sdk.Context, tx sdk.Tx, simulate bool) (sdk.Context, error) {
		anteCalls++
		s.Require().True(simulate)
		for index, msg := range tx.GetMsgs() {
			s.Require().True(issuer.Issue(ctx, msg, index))
		}
		return ctx, nil
	})
	baseapptestutil.RegisterInterfaces(s.encCfg.InterfaceRegistry)
	msg := &baseapptestutil.MsgCounter{Signer: s.addrs[0].String()}
	baseapptestutil.RegisterCounterServer(s.baseApp.MsgServiceRouter(), approvedCounter{run: func(goCtx context.Context, req *baseapptestutil.MsgCounter) (*baseapptestutil.MsgCreateCounterResponse, error) {
		dispatchCalls++
		s.Require().True(approval.Require(sdk.UnwrapSDKContext(goCtx), req, verifier), "MsgExec must dispatch in its own approved scope")
		return &baseapptestutil.MsgCreateCounterResponse{}, nil
	}})
	exec := authz.NewMsgExec(s.addrs[0], []sdk.Msg{msg})
	_, err := k.Exec(s.ctx.WithExecMode(sdk.ExecModeSimulate), &exec)
	s.Require().NoError(err)
	s.Require().Equal(1, anteCalls)
	s.Require().Equal(1, dispatchCalls)

	// A grantee with no grant must never reach an issuer-bearing admission check.
	exec = authz.NewMsgExec(s.addrs[2], []sdk.Msg{msg})
	_, err = k.Exec(s.ctx, &exec)
	s.Require().ErrorIs(err, authz.ErrNoAuthorizationFound)
	s.Require().Equal(1, anteCalls)
	s.Require().Equal(1, dispatchCalls)
}

type approvedCounter struct {
	run func(context.Context, *baseapptestutil.MsgCounter) (*baseapptestutil.MsgCreateCounterResponse, error)
}

func (c approvedCounter) IncrementCounter(ctx context.Context, req *baseapptestutil.MsgCounter) (*baseapptestutil.MsgCreateCounterResponse, error) {
	return c.run(ctx, req)
}
