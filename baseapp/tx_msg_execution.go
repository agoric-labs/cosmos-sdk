package baseapp

import (
	"github.com/cosmos/cosmos-sdk/baseapp/approval"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ConsumeTxMsgExecution claims the current execution-only scope once. Receipt
// policies should use approval.Require with all required receipt verifiers.
// [AGORIC]: Compatibility entry point for the fork's execution-scope protocol;
// scope creation now lives in the shared baseapp/approval package.
func ConsumeTxMsgExecution(ctx sdk.Context, msg sdk.Msg) (int, bool) {
	return approval.ConsumeExecution(ctx, msg)
}
