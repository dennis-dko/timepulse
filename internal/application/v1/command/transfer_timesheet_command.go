package command

// TransferTimesheetCommand moves an entry to another project.
type TransferTimesheetCommand struct {
	ID        uint
	ProjectID uint

	// ActorID is who is moving it, zero where authentication is switched off.
	ActorID uint

	// Owner is whose the entry was when the mover was allowed to move it; see
	// UpdateTimesheetCommand.Owner.
	Owner uint
}
