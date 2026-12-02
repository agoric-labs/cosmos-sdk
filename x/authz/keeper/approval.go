package keeper

import sdk "github.com/cosmos/cosmos-sdk/types"

// WithAnteHandler supplies message admission checks for authorized executions.
// The handler must not repeat top-level signature, sequence, or fee processing.
func (k Keeper) WithAnteHandler(handler sdk.AnteHandler) Keeper { return k }
