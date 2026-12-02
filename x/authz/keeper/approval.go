package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	protov2 "google.golang.org/protobuf/proto"
)

// WithAnteHandler supplies message admission checks for authorized executions.
// [AGORIC]: Supply the application's shared receipt-issuing admission decorators
// to MsgExec without delegating top-level transaction authentication to it.
// The handler must not repeat top-level signature, sequence, or fee processing.
// Configure the keeper before copies are supplied to module registration.
func (k Keeper) WithAnteHandler(handler sdk.AnteHandler) Keeper {
	k.anteHandler = handler
	return k
}

// [AGORIC]: messageTx exposes the constituent message without impersonating a signed or
// fee-bearing transaction. Signer extraction already supplied its v2 view.
type messageTx struct {
	msg   sdk.Msg
	msgV2 protov2.Message
}

func (tx messageTx) GetMsgs() []sdk.Msg                    { return []sdk.Msg{tx.msg} }
func (tx messageTx) GetMsgsV2() ([]protov2.Message, error) { return []protov2.Message{tx.msgV2}, nil }
