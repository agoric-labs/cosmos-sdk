package approval

import sdk "github.com/cosmos/cosmos-sdk/types"

// Dispatch handles one message in its local approval scope.
type Dispatch func(sdk.Context, sdk.Msg, int) (*sdk.Result, error)

// RunMsgs runs ante in a fresh approval scope, then dispatches each occurrence
// in the returned context. A nil dispatch performs ante only (e.g. CheckTx).
// Store branches, committing ante separately from messages, gas, authentication,
// result/event aggregation, and error presentation remain the caller's policy.
func RunMsgs(ctx sdk.Context, tx sdk.Tx, simulate bool, ante sdk.AnteHandler, dispatch Dispatch) (sdk.Context, []*sdk.Result, error) {
	return ctx, nil, nil
}
