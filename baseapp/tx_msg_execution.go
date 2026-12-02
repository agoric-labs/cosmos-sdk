package baseapp

import (
	"reflect"
	"sync"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type txMsgExecutionKey struct{}

// Copies of an sdk.Context share this scope, including its consumption and
// revocation. It is never persisted or reused for another handler invocation.
type txMsgExecution struct {
	mu     sync.Mutex
	msg    sdk.Msg
	index  int
	active bool
	used   bool
}

// ConsumeTxMsgExecution claims the current top-level transaction message's
// execution scope. It returns the message index and true exactly once for the
// matching request, while its BaseApp handler invocation is active.
// Nested dispatch, direct calls, and contexts retained after return cannot claim
// a scope for a different message. This does not establish ante admission.
func ConsumeTxMsgExecution(ctx sdk.Context, msg sdk.Msg) (int, bool) {
	scope, ok := ctx.Value(txMsgExecutionKey{}).(*txMsgExecution)
	if !ok {
		return -1, false
	}
	// Request identity must be pointer identity, never protobuf equality. Reject
	// non-pointer requests rather than comparing potentially uncomparable values.
	v := reflect.ValueOf(msg)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return -1, false
	}
	scope.mu.Lock()
	defer scope.mu.Unlock()
	if !scope.active || scope.used || scope.msg != msg {
		return -1, false
	}
	scope.used = true
	return scope.index, true
}

func runTxMsg(ctx sdk.Context, msg sdk.Msg, index int, handler MsgServiceHandler) (*sdk.Result, error) {
	scope := &txMsgExecution{msg: msg, index: index, active: true}
	defer func() {
		scope.mu.Lock()
		defer scope.mu.Unlock()
		scope.active = false
		scope.msg = nil
	}()
	return handler(ctx.WithValue(txMsgExecutionKey{}, scope), msg)
}
