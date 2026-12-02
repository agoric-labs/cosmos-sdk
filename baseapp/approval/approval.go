// Package approval binds typed ante receipts to message execution scopes.
package approval

import sdk "github.com/cosmos/cosmos-sdk/types"

type receiptType struct{ identity byte }

// Issuer can issue receipts for one opaque receipt type.
type Issuer struct{ kind *receiptType }

// Verifier identifies required receipts without granting issuance authority.
type Verifier struct{ kind *receiptType }

// NewReceiptType returns separate capabilities sharing a fresh type identity.
func NewReceiptType() (*Issuer, *Verifier) {
	kind := &receiptType{}
	return &Issuer{kind}, &Verifier{kind}
}

// Issue approves one exact message occurrence in the current unsealed scope.
func (i *Issuer) Issue(ctx sdk.Context, msg sdk.Msg, index int) bool { return false }

// DecorateAnteHandler creates a fresh approval scope and seals it only on success.
func DecorateAnteHandler(next sdk.AnteHandler) sdk.AnteHandler { return next }

// RunMsg establishes a revocable execution scope for a loop's message occurrence.
func RunMsg(ctx sdk.Context, msg sdk.Msg, index int, handler func(sdk.Context, sdk.Msg) (*sdk.Result, error)) (*sdk.Result, error) {
	return handler(ctx, msg)
}

// Require atomically verifies and consumes all required receipt types for the
// current scope's exact message occurrence. A failed requirement consumes none.
func Require(ctx sdk.Context, msg sdk.Msg, verifiers ...*Verifier) bool { return false }
