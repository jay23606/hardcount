package subscription

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gethardcount/hardcount/internal/domain"
	"github.com/gethardcount/hardcount/internal/errs"
	"github.com/gethardcount/hardcount/internal/platform/clock"
)

var errPlanReadDown = errors.New("connection reset by peer")

// failingPlanReader answers every plan read with err.
type failingPlanReader struct{ err error }

func (f failingPlanReader) GetPlan(context.Context, string, string) (domain.Plan, error) {
	return domain.Plan{}, f.err
}

// TestCreate_PlanReadErrorOrNoIntervalStops: the plan's billing interval
// anchors the first period, so a plan that cannot be read, or has no
// interval, stops the create with nothing written (#1449). It never anchors
// the period as monthly: a yearly plan would get a one-month first period,
// billed as a month. A plan with no interval is an internal fault, not a
// validation error. Mutation-verify: anchor as monthly on an empty interval
// → the subtest writes a subscription.
func TestCreate_PlanReadErrorOrNoIntervalStops(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2025, 11, 29, 10, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		plans PlanReader
		field string
	}{
		{"plan with no interval", &fakePlanReader{plans: map[string]domain.Plan{"p": {ID: "p"}}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mem := newMemStore()
			svc := NewService(mem, clock.NewFake(now))
			svc.SetPlanReader(tc.plans)
			_, err := svc.Create(ctx, "t1", CreateInput{Code: "now", DisplayName: "n", CustomerID: "c", PlanID: "p"})
			if err == nil || errs.Field(err) != tc.field {
				t.Fatalf("err = %v (field %q), want an error on field %q", err, errs.Field(err), tc.field)
			}
			if len(mem.subs) != 0 {
				t.Fatalf("%d subscriptions written, want none", len(mem.subs))
			}
		})
	}
}

// TestCreate_PlanDatabaseErrorIsNotPlanNotFound: a database fault while the
// create reads its plan is a server error, not "plan not found" (#1560). The
// 422 is for a plan that does not exist (errs.ErrNotFound) only. The fault is
// returned wrapped, and nothing is written.
func TestCreate_PlanDatabaseErrorIsNotPlanNotFound(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2025, 11, 29, 10, 0, 0, 0, time.UTC)
	mem := newMemStore()
	svc := NewService(mem, clock.NewFake(now))
	svc.SetPlanReader(failingPlanReader{err: errPlanReadDown})
	_, err := svc.Create(ctx, "t1", CreateInput{Code: "now", DisplayName: "n", CustomerID: "c", PlanID: "p"})
	if !errors.Is(err, errPlanReadDown) || errs.Field(err) != "" {
		t.Fatalf("err = %v (field %q), want the database error returned as a server error", err, errs.Field(err))
	}
	if len(mem.subs) != 0 {
		t.Fatalf("%d subscriptions written, want none", len(mem.subs))
	}
}

// TestSchedulePlanChange_PlanReadFaultIsServerError: a plan change reads the
// new plan and the subscription's current plan (#1560). A database fault on
// either is a server error, not "plan not found", and nothing is scheduled. A
// current plan that is missing is a server fault too, since a plan cannot be
// deleted while a subscription uses it.
func TestSchedulePlanChange_PlanReadFaultIsServerError(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name      string
		plans     PlanReader
		wantCause error
	}{
		{"new plan database error", failingPlanReader{err: errPlanReadDown}, errPlanReadDown},
		{"current plan missing", &plansMock{plans: map[string]domain.Plan{
			"plan_new": {ID: "plan_new", Currency: "USD", BaseBillTiming: domain.BillInAdvance},
		}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newMemStore()
			subID := seedSub(t, store, "t1", "cus_1", "plan_old")
			svc := NewService(store, nil)
			svc.SetPlanReader(tc.plans)
			_, err := svc.SchedulePlanChange(ctx, "t1", subID, PlanChangeInput{PlanID: "plan_new"})
			if err == nil || errs.Field(err) != "" || errors.Is(err, errs.ErrNotFound) {
				t.Fatalf("err = %v (field %q), want a server error, not a not-found answer", err, errs.Field(err))
			}
			if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
				t.Fatalf("err = %v, want it to wrap %v", err, tc.wantCause)
			}
			if len(store.events) != 0 {
				t.Fatalf("%d events queued, want none", len(store.events))
			}
		})
	}
}
