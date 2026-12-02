// Package approval binds typed ante receipts to message execution scopes.
// [AGORIC]: Fork-local protocol shared by top-level and nested message loops;
// receipt issuance and verification are separate capabilities.
package approval

import (
	"reflect"
	"sync"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type receiptType struct{ _ byte }

// Issuer can issue receipts for one opaque receipt type. Keep it with the
// decorator that performs that check; share its Verifier with message servers.
type Issuer struct{ kind *receiptType }

// Verifier identifies required receipts without granting issuance authority.
// Its zero value cannot verify receipts, and it exposes no issuer capability.
type Verifier struct{ kind *receiptType }

// NewReceiptType returns separate capabilities sharing a fresh type identity.
// The nonzero-sized allocation guarantees distinct identities without counters,
// randomness, or addresses in consensus-visible state.
func NewReceiptType() (*Issuer, *Verifier) {
	kind := &receiptType{}
	return &Issuer{kind}, &Verifier{kind}
}

type scopeKey struct{}
type executionKey struct{}

type scope struct {
	mu         sync.Mutex
	msgs       []sdk.Msg
	receipts   []map[*receiptType]bool
	dispatched []bool
	issuing    bool
	sealed     bool
}

type execution struct {
	mu       sync.Mutex
	msg      sdk.Msg
	index    int
	approval *scope
	active   bool
	used     bool
}

func currentScope(ctx sdk.Context) *scope {
	s, _ := ctx.Value(scopeKey{}).(*scope)
	return s
}

func currentExecution(ctx sdk.Context) *execution {
	e, _ := ctx.Value(executionKey{}).(*execution)
	return e
}

func sameMessage(a, b sdk.Msg) bool {
	av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
	return av.Kind() == reflect.Ptr && bv.Kind() == reflect.Ptr && !av.IsNil() && !bv.IsNil() && a == b
}

// Issue approves one exact message occurrence in the current unsealed scope.
// A missing scope, zero issuer, mismatched request/index, or finished ante chain
// returns false. Context copies share the same issuance lifecycle.
func (i *Issuer) Issue(ctx sdk.Context, msg sdk.Msg, index int) bool {
	s := currentScope(ctx)
	if i == nil || i.kind == nil || s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.issuing || index < 0 || index >= len(s.msgs) || !sameMessage(s.msgs[index], msg) {
		return false
	}
	if s.receipts[index] == nil {
		s.receipts[index] = make(map[*receiptType]bool)
	}
	s.receipts[index][i.kind] = true
	return true
}

// DecorateAnteHandler creates a fresh approval scope and seals it only on
// success. An error or panic permanently closes issuance without sealing.
// A child scope replaces the parent's entire approval namespace, so missing
// receipt types can never be satisfied by looking through the parent context.
func DecorateAnteHandler(next sdk.AnteHandler) sdk.AnteHandler {
	return func(ctx sdk.Context, tx sdk.Tx, simulate bool) (sdk.Context, error) {
		msgs := append([]sdk.Msg(nil), tx.GetMsgs()...)
		s := &scope{msgs: msgs, receipts: make([]map[*receiptType]bool, len(msgs)), dispatched: make([]bool, len(msgs)), issuing: true}
		success := false
		defer func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.issuing = false
			s.sealed = success
		}()
		newCtx, err := next(ctx.WithValue(scopeKey{}, s), tx, simulate)
		success = err == nil
		return newCtx, err
	}
}

// RunMsg establishes a revocable execution scope for a loop's message occurrence.
// A nested call must have its own sealed ante scope to use receipts. Otherwise
// the handler still runs, but receives no approval authority. Ordinary Cosmos
// messages therefore need no receipt policy. Never rewrite a caller's top-level
// message index here: index is local to this approval scope.
func RunMsg(ctx sdk.Context, msg sdk.Msg, index int, handler func(sdk.Context, sdk.Msg) (*sdk.Result, error)) (*sdk.Result, error) {
	s := currentScope(ctx)
	parent := currentExecution(ctx)
	if s != nil {
		if parent != nil {
			parent.mu.Lock()
			inherited := parent.approval == s || !parent.active
			parent.mu.Unlock()
			if inherited {
				s = nil
			}
		}
		if s != nil {
			s.mu.Lock()
			valid := s.sealed && index >= 0 && index < len(s.msgs) && sameMessage(s.msgs[index], msg) && !s.dispatched[index]
			if valid {
				s.dispatched[index] = true
			}
			s.mu.Unlock()
			if !valid {
				s = nil
			}
		}
	}
	e := &execution{msg: msg, index: index, approval: s, active: true}
	defer func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		e.active = false
		e.msg = nil
	}()
	// Explicitly mask an unusable inherited scope, rather than falling back to it.
	ctx = ctx.WithValue(scopeKey{}, s).WithValue(executionKey{}, e)
	return handler(ctx, msg)
}

// ConsumeExecution claims an active execution scope without requiring receipts.
// It is useful for execution-only protocols; receipt policies should use Require.
func ConsumeExecution(ctx sdk.Context, msg sdk.Msg) (int, bool) {
	e := currentExecution(ctx)
	if e == nil {
		return -1, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.active || e.used || !sameMessage(e.msg, msg) || currentScope(ctx) != e.approval {
		return -1, false
	}
	e.used = true
	return e.index, true
}

// Require atomically verifies and consumes all required receipt types for the
// current scope's exact message occurrence. A failed requirement consumes none.
// No receipts are usable outside dispatch or after its return, error, or panic.
func Require(ctx sdk.Context, msg sdk.Msg, verifiers ...*Verifier) bool {
	e := currentExecution(ctx)
	if e == nil || len(verifiers) == 0 {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	s := currentScope(ctx)
	if !e.active || e.used || s == nil || e.approval != s || !sameMessage(e.msg, msg) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.sealed {
		return false
	}
	for _, v := range verifiers {
		if v == nil || v.kind == nil || !s.receipts[e.index][v.kind] {
			return false
		}
	}
	e.used = true
	return true
}

// Decorate issues this type's receipts only when check calls its continuation.
// A later chain failure still prevents the enclosing approval from sealing.
// The matcher can restrict issuance to messages participating in this policy.
func (i *Issuer) Decorate(check sdk.AnteDecorator, matches func(sdk.Msg) bool) sdk.AnteDecorator {
	return receiptDecorator{issuer: i, check: check, matches: matches}
}

type receiptDecorator struct {
	issuer  *Issuer
	check   sdk.AnteDecorator
	matches func(sdk.Msg) bool
}

func (d receiptDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	msgs := tx.GetMsgs()
	return d.check.AnteHandle(ctx, tx, simulate, func(ctx sdk.Context, tx sdk.Tx, simulate bool) (sdk.Context, error) {
		for index, msg := range msgs {
			if d.matches == nil || d.matches(msg) {
				d.issuer.Issue(ctx, msg, index)
			}
		}
		return next(ctx, tx, simulate)
	})
}
