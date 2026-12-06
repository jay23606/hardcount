package api

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	_ "time/tzdata" // America/New_York on machines without a zoneinfo database

	"github.com/gethardcount/hardcount/internal/auth"
)

// fixedZones stands in for the billing engine: every tenant keeps loc.
type fixedZones struct{ loc *time.Location }

func (z fixedZones) TenantLocation(context.Context, string) (*time.Location, error) {
	return z.loc, nil
}

// stopAfterSpanCheck counts the audit rows an export tries to write, then
// fails the write. An accepted range therefore stops before any store is
// touched, and the count shows the range got past the span check.
type stopAfterSpanCheck struct{ attempts int }

func (a *stopAfterSpanCheck) Log(context.Context, string, string, string, string, string, map[string]any) error {
	a.attempts++
	return errors.New("audit stub: stop before streaming")
}

func serveUsageExport(from, to time.Time, zones exportZones, auditor exportAuditor) *httptest.ResponseRecorder {
	target := "/v1/exports/usage-events.csv?from=" + from.Format(time.RFC3339) + "&to=" + to.Format(time.RFC3339)
	req := httptest.NewRequest("GET", target, nil)
	req = req.WithContext(auth.WithTenantID(req.Context(), "tnt_test"))
	rec := httptest.NewRecorder()
	(&exportsHandler{audit: auditor, zones: zones}).exportUsageEvents(rec, req)
	return rec
}

// A usage-events export of exactly 366 tenant calendar days is accepted even
// when the range crosses a clock change, which makes the 24-hour span one hour
// longer.
func TestUsageEventsExport_Accepts366CalendarDaysAcrossAClockChange(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	from, _ := time.Parse(time.RFC3339, "2027-11-07T00:00:00-04:00") // EDT
	to, _ := time.Parse(time.RFC3339, "2028-11-07T00:00:00-05:00")   // EST, 366 tenant days later

	auditor := &stopAfterSpanCheck{}
	rec := serveUsageExport(from, to, fixedZones{ny}, auditor)

	if rec.Code == 400 {
		t.Fatalf("366-calendar-day range refused: got 400 %s", strings.TrimSpace(rec.Body.String()))
	}
	if auditor.attempts != 1 {
		t.Fatalf("range did not reach the audit row (span check not passed): audit attempts=%d code=%d", auditor.attempts, rec.Code)
	}
}

// One calendar day past the cap is still refused, before any audit row.
func TestUsageEventsExport_Refuses367CalendarDaysAcrossAClockChange(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	from, _ := time.Parse(time.RFC3339, "2027-11-07T00:00:00-04:00")
	to, _ := time.Parse(time.RFC3339, "2028-11-08T00:00:00-05:00") // 367 tenant days later

	auditor := &stopAfterSpanCheck{}
	rec := serveUsageExport(from, to, fixedZones{ny}, auditor)

	if rec.Code != 400 {
		t.Fatalf("367-calendar-day range accepted: got %d", rec.Code)
	}
	if auditor.attempts != 0 {
		t.Fatalf("refused range still wrote %d audit row(s)", auditor.attempts)
	}
}

// An export that fails mid-stream ends the file with an EXPORT_INCOMPLETE
// record: its status is already 200, so the file is the only place a cut can
// show.
func TestExportAbort_EndsTheFileWithAnIncompleteMarker(t *testing.T) {
	rec := httptest.NewRecorder()
	cw := writeCSVHeaders(rec, httptest.NewRequest("GET", "/v1/exports/customers.csv", nil), "customers")
	_ = cw.Write([]string{"id", "email"})
	_ = cw.Write([]string{"cus_1", "a@b.test"})

	exportAbort(context.Background(), cw, "customers", context.DeadlineExceeded)

	body := rec.Body.String()
	if !strings.Contains(body, "EXPORT_INCOMPLETE") {
		t.Fatalf("aborted export missing the EXPORT_INCOMPLETE marker:\n%s", body)
	}
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if !strings.HasPrefix(lines[len(lines)-1], "EXPORT_INCOMPLETE") {
		t.Errorf("marker is not the final record:\n%s", body)
	}
}
