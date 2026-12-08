package model

import (
	"math"
	"time"
)

// Timesheet model
//
// There is no status. An entry used to travel open -> submitted -> approved, with
// an approved one locked against further change - which needs somebody to do the
// approving. There is nobody: everyone keeps their own hours, and the built-in
// administrator runs the installation rather than reviewing other people's work.
// A review path with no reviewer is a step that only ever gets in the way of the
// person who recorded the time, so it is gone, along with the column that carried
// it.
type Timesheet struct {
	ID     uint
	UserID uint

	// ProjectID is optional: hours can be recorded first and categorised
	// later, or left uncategorised entirely.
	ProjectID *uint

	Date          time.Time
	DurationHours float64
	Description   *string

	// CreatedAt is when the entry was recorded and UpdatedAt when it was last
	// changed. Neither is Date, which is the day the work was done - the one field
	// a correction leaves alone, and therefore the one that cannot say whether the
	// figure has moved since somebody first wrote it down.
	//
	// Zero means unknown rather than 1970: an entry booked before the columns
	// existed has no recorded moment, and nothing invents one for it. Both are
	// written by the repository, so every write path gets them without each caller
	// remembering to.
	CreatedAt time.Time
	UpdatedAt time.Time

	// RecordedBy and UpdatedBy are the manager who booked the entry and the one who
	// last changed it, where that was not its owner, and nil where it was: what a
	// manager does in somebody's name stays readable by the person it belongs to.
	// Ids without a foreign key, as in the administration log - an erased manager
	// leaves a number that names nobody, not a gap in somebody else's record.
	RecordedBy *uint
	UpdatedBy  *uint
}

// HasProject reports whether the entry is assigned to a project.
func (t *Timesheet) HasProject() bool {
	return t.ProjectID != nil && *t.ProjectID != 0
}

// SettledHours takes back out of a sum of hours what the addition put in, by
// rounding it to a billionth of an hour - the slack the daily cap compares with.
//
// The daily cap forgives the arithmetic when it compares; a figure that is shown
// has to be forgiven before it leaves. 0.1 + 5.1 + 2.8 is eight hours on paper
// and a hair under here, so a day that met its target exactly had a balance of
// -8.9e-16 - and a screen deciding the sign and the colour from the value showed
// the person "-0.00" in red. Never a negative zero either, which prints the same.
//
// In the domain rather than beside the cap, because the reports the domain
// totals leave through the API as much as the application's figures do.
func SettledHours(hours float64) float64 {
	// Multiplied and divided by the exact 1e9 rather than by the slack, which has
	// no exact binary form: 8e9 / 1e9 is 8, and 8e9 * 1e-9 is not.
	value := math.Round(hours*1e9) / 1e9
	if value == 0 {
		return 0
	}

	return value
}
