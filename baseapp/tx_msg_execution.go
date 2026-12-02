package baseapp

import (
	"github.com/cosmos/cosmos-sdk/baseapp/approval"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ConsumeTxMsgExecution claims the current execution-only scope once. Receipt
// policies should use approval.Require with all required receipt verifiers.
func ConsumeTxMsgExecution(ctx sdk.Context, msg sdk.Msg) (int, bool) {
	return approval.ConsumeExecution(ctx, msg)
}

func runTxMsg(ctx sdk.Context, msg sdk.Msg, index int, handler MsgServiceHandler) (*sdk.Result, error) {
	return approval.RunMsg(ctx, msg, index, handler)
}
