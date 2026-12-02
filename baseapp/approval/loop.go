package approval

import sdk "github.com/cosmos/cosmos-sdk/types"

// Dispatch handles one message in its local approval scope.
type Dispatch func(sdk.Context, sdk.Msg, int) (*sdk.Result, error)

// RunMsgs runs ante in a fresh approval scope, then dispatches each occurrence
// in the returned context.
// [AGORIC]: Shared lifecycle for BaseApp and authenticated nested loops. A nil dispatch performs ante only (e.g. CheckTx).
// All unused approvals expire when the loop returns or panics.
// Store branches, committing ante separately from messages, gas, authentication,
// result/event aggregation, and error presentation remain the caller's policy.
func RunMsgs(ctx sdk.Context, tx sdk.Tx, simulate bool, ante sdk.AnteHandler, dispatch Dispatch) (sdk.Context, []*sdk.Result, error) {
	if ante == nil {
		ante = func(ctx sdk.Context, _ sdk.Tx, _ bool) (sdk.Context, error) { return ctx, nil }
	}
	// Snapshot the occurrences before ante, just like the approval scope itself.
	msgs := append([]sdk.Msg(nil), tx.GetMsgs()...)
	var owned *scope
	var checkedCtx sdk.Context
	defer func() {
		closeApproval := func(s *scope) {
			if s != nil {
				s.mu.Lock()
				defer s.mu.Unlock()
				s.issuing, s.sealed = false, false
			}
		}
		closeApproval(owned)
		// Accommodate an already-decorated antehandler returning its own scope.
		if checkedCtx.Context() != nil {
			if returned := currentScope(checkedCtx); returned != owned {
				closeApproval(returned)
			}
		}
	}()
	var err error
	checkedCtx, err = DecorateAnteHandler(func(ctx sdk.Context, tx sdk.Tx, simulate bool) (sdk.Context, error) {
		owned = currentScope(ctx)
		return ante(ctx, tx, simulate)
	})(ctx, tx, simulate)
	if err != nil || dispatch == nil {
		return checkedCtx, nil, err
	}
	results := make([]*sdk.Result, 0, len(msgs))
	for index, msg := range msgs {
		result, err := RunMsg(checkedCtx, msg, index, func(ctx sdk.Context, msg sdk.Msg) (*sdk.Result, error) {
			return dispatch(ctx, msg, index)
		})
		if err != nil {
			return checkedCtx, nil, err
		}
		results = append(results, result)
	}
	return checkedCtx, results, nil
}
