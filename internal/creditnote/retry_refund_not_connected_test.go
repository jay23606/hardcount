package creditnote

import (
	"context"
	"testing"

	"github.com/gethardcount/hardcount/internal/domain"
	"github.com/gethardcount/hardcount/internal/errs"
)

// notConnectedRefunder is a refunder whose tenant has no Stripe keys for the
// mode: it says so before any Stripe call.
type notConnectedRefunder struct {
	*fakeRefunder
}

func (notConnectedRefunder) StripeConnected(context.Context) (bool, error) {
	return false, nil
}

// Retry refund with Stripe not connected answers 409 stripe_not_connected, and
// the failed refund stays failed: Stripe is never called.
func TestRetryRefund_StripeNotConnectedAnswers409AndLeavesTheNote(t *testing.T) {
	t.Parallel()
	svc, store, _, refunder := setupRefundSvc(t)
	refunder.failWith = errRefundRefused
	cn, err := svc.CreateRefund(context.Background(), "t1", RefundInput{InvoiceID: "inv_paid", Reason: "fraudulent"})
	if err != nil {
		t.Fatalf("CreateRefund: %v", err)
	}
	if cn.RefundStatus != domain.RefundFailed {
		t.Fatalf("refund_status after a refusal = %q, want failed", cn.RefundStatus)
	}
	refunder.failWith = nil
	callsBefore := len(refunder.calls)
	svc.refunder = notConnectedRefunder{refunder}

	_, err = svc.RetryRefund(context.Background(), "t1", cn.ID)
	if got := errs.Code(err); got != errs.CodeStripeNotConnected {
		t.Fatalf("RetryRefund error code = %q (err %v), want %q", got, err, errs.CodeStripeNotConnected)
	}
	if got := store.notes[cn.ID].RefundStatus; got != domain.RefundFailed {
		t.Fatalf("refund_status = %q, want failed: the note must be unchanged", got)
	}
	if len(refunder.calls) != callsBefore || len(refunder.findCalls) != 0 {
		t.Fatalf("Stripe calls on retry: creates %d (was %d), lookups %d; want none",
			len(refunder.calls), callsBefore, len(refunder.findCalls))
	}
}
