package pricing

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/gethardcount/hardcount/internal/errs"
)

// noRows is a row whose scan finds no row, as a query for an unknown plan does.
type noRows struct{}

func (noRows) Scan(...any) error { return sql.ErrNoRows }

// TestScanPlan_NoRowIsErrNotFound: the subscription service answers a plan
// that does not exist with 422, and any other plan-read error with 500
// (#1560). That split holds only if a missing plan is errs.ErrNotFound.
func TestScanPlan_NoRowIsErrNotFound(t *testing.T) {
	_, err := scanPlan(noRows{})
	if !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("err = %v, want errs.ErrNotFound for a plan with no row", err)
	}
}
