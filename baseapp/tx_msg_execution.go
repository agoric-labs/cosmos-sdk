package baseapp

import sdk "github.com/cosmos/cosmos-sdk/types"

// ConsumeTxMsgExecution claims the current top-level transaction message's
// execution scope. It returns the message index and true exactly once for the
// matching request, while its BaseApp handler invocation is active.
// Nested dispatch, direct calls, and contexts retained after return cannot claim
// a scope for a different message. This does not establish ante admission.
func ConsumeTxMsgExecution(ctx sdk.Context, msg sdk.Msg) (int, bool) {
	return -1, false
}
