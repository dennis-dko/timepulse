package service

import (
	"context"
	"time"

	"github.com/dennis-dko/timepulse/internal/domain/model"
	"github.com/dennis-dko/timepulse/internal/domain/repository"
	"github.com/dennis-dko/timepulse/internal/support/apperror"
)

// UserDomainService holds the rules about what an account may be made: the
// built-in administrator keeps a role that can still administer and stays in
// use, and nobody takes their own account out of use.
type UserDomainService struct {
	userRepository repository.UserRepository
	roleRepository repository.RoleRepository
}

// NewUserDomainService needs the roles to see what the one an account is moved
// to may do.
func NewUserDomainService(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
) *UserDomainService {
	return &UserDomainService{
		userRepository: userRepo,
		roleRepository: roleRepo,
	}
}

// AssignRoleToUser moves a user to the named role.
func (s *UserDomainService) AssignRoleToUser(
	ctx context.Context,
	userID uint,
	roleName string,
) (*model.User, error) {
	user, err := s.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Held from finding the role to writing the account, so the role cannot be
	// deleted in between.
	release := s.roleRepository.Hold()
	defer release()

	role, err := s.roleRepository.GetByName(ctx, roleName)
	if err != nil {
		return nil, err
	}

	// The built-in administrator must keep a role that can still administer,
	// otherwise an installation can be locked out of its own user management.
	if user.IsSystem && !role.Has(model.PermRoleWrite) {
		return nil, apperror.Conflictf(
			"the built-in administrator cannot be moved to role %q, which lacks %q",
			role.Name, model.PermRoleWrite).
			WithCode("adminRoleMustAdminister", role.Name, model.PermRoleWrite)
	}

	user.RoleID = role.ID

	if err := s.userRepository.SetRole(ctx, user); err != nil {
		return nil, err
	}

	return s.userRepository.GetByID(ctx, userID)
}

// SetAccess decides whether an account may be used: in use, deactivated until
// somebody activates it again, or locked to the end of lastDay where the account
// keeps its days. Its hours stay either way, which is the point: before this,
// keeping somebody out meant deleting the account and everything recorded
// against it.
//
// Two accounts are refused. The built-in administrator is the guaranteed way
// back into an installation, and taking it out of use would leave none. And
// nobody changes their own here: an administrator who locked themselves out
// would need somebody else to let them back in, and there is no version of
// that anybody meant to do.
//
// actor is whoever asks, as an account rather than an id beside userID, which a
// transposed call would turn into locking the caller instead.
// instanceTimezone is the installation's, for an account that keeps no zone of
// its own.
func (s *UserDomainService) SetAccess(
	ctx context.Context,
	actor *model.User,
	userID uint,
	access model.Access,
	lastDay *time.Time,
	instanceTimezone string,
) (*model.User, error) {
	user, err := s.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.IsSystem {
		return nil, apperror.Conflictf("the built-in administrator cannot be taken out of use").
			WithCode("cannotDeactivateBuiltInAdmin")
	}

	if actor != nil && actor.ID == user.ID {
		return nil, apperror.Conflictf("an account cannot take itself out of use").
			WithCode("cannotDeactivateOwnAccount")
	}

	// Whole seconds, which is what MySQL keeps: a moment it rounds on the way in
	// would read back as a different one.
	now := time.Now().Truncate(time.Second)

	switch access {
	case model.AccessActive:
		user.DeactivatedAt, user.LockedUntil = nil, nil
	case model.AccessDeactivated:
		takeOutOfUse(user, now)
		user.LockedUntil = nil
	case model.AccessLocked:
		if lastDay == nil {
			return nil, apperror.Invalidf("a lock needs the last day it lasts").WithCode("lockNeedsALastDay")
		}

		end := model.LockEnd(*lastDay, user.TimezoneOf(instanceTimezone))
		if !now.Before(end) {
			return nil, apperror.Invalidf("a lock cannot end before today").WithCode("lockEndsInThePast")
		}

		takeOutOfUse(user, now)
		user.LockedUntil = &end
	default:
		return nil, apperror.Invalidf("an account is active, deactivated or locked, not %q", access).
			WithCode("unknownAccess", string(access))
	}

	// An administrator's choice, whatever it is: an account they take out of use
	// is not put back by the directory switching it on, which only undoes what a
	// synchronisation did.
	user.DeactivatedByDirectory = false

	if err := s.userRepository.SetAccess(ctx, user); err != nil {
		return nil, err
	}

	return s.userRepository.GetByID(ctx, user.ID)
}

// takeOutOfUse dates an account's leaving use to now, unless it is already out
// of use: turning a deactivation into a lock, or a lock into a deactivation, is
// still the same absence, and the date says when it began.
func takeOutOfUse(user *model.User, now time.Time) {
	if user.AccessAt(now) == model.AccessActive {
		user.DeactivatedAt = &now
	}
}
