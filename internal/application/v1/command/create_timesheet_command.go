package command

import (
	"time"

	"github.com/dennis-dko/timepulse/internal/application/v1/common"
)

// CreateTimesheetCommand command to create new timesheet
type CreateTimesheetCommand struct {
	UserID        uint
	ProjectID     uint
	Date          time.Time
	DurationHours float64
	Description   *string

	// RecordedBy is the manager booking in UserID's name, zero for the owner.
	RecordedBy uint

	// RefuseTwin answers a booking whose day already holds the same project,
	// hours and description instead of booking it, so the interface can ask
	// first. Two equal hours on one day can be true, so it is the caller's to ask
	// for, and a caller that does not books as it always did.
	RefuseTwin bool
}

// CreateTimesheetCommandResult command to get create result of new timesheet
type CreateTimesheetCommandResult struct {
	Result *common.TimesheetResult
}
