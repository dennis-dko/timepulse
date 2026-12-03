package service

import (
	"context"
	"slices"

	"github.com/dennis-dko/timepulse/internal/domain/model"
	"github.com/dennis-dko/timepulse/internal/domain/repository"
	"github.com/dennis-dko/timepulse/internal/support/apperror"
)

// roleForArrival is the role an account the directory brings in starts with.
//
// One function for both ways an account arrives, a first sign-in and a
// synchronisation, because each used to decide this for itself and both decided
// it the same wrong way: the everyday role fixed at start-up, whatever the
// directory settings said.
//
// The directory's default role where it names a role that exists and holds none
// of the built-in administrator's rights; fallback otherwise. A role that has gone
// since it was chosen is not a reason to turn somebody away at the door, and a
// role that administers is never handed out this way - sign-in refuses to let the
// directory claim an administering account, and a default that administers would
// give every entry anybody writes to the directory the accounts, the roles or the
// installation itself. The settings refuse to store one; this catches a role given
// one of those rights afterwards.
func roleForArrival(
	ctx context.Context,
	roles repository.RoleRepository,
	configured, fallback string,
) (*model.Role, error) {
	if configured != "" && configured != fallback {
		role, err := roles.GetByName(ctx, configured)

		switch {
		case err == nil && !roleHoldsAdministration(role):
			return role, nil
		case err != nil && apperror.KindOf(err) != apperror.KindNotFound:
			return nil, err
		}
	}

	return roles.GetByName(ctx, fallback)
}

// roleHoldsAdministration reports whether a role holds any of the built-in
// administrator's rights - over the accounts, the roles or the installation.
// Such a role is never the one every account from the directory starts with,
// and a local account holding it is never taken over by a directory entry
// naming its address.
//
// Three of the six are the installation itself, a step or two apart:
// settings:manage is it, roles:write can tick it on a role, and users:write can
// hand that role - or the admin role itself - to any account, its holder's own
// included. Guarding one without the others leaves the door beside the one that
// was locked, and users:write was that door until 2026-11-14. The other three -
// reading every account, reading the roles, deleting an account - were asked
// only of the default role until the maintainer decided on 2026-12-03 that both
// ways in ask the same six: they are not a working day either, and nobody
// chose to hand them to whoever can write an entry to the directory.
func roleHoldsAdministration(role *model.Role) bool {
	return slices.ContainsFunc(model.SystemAdminPermissions(), func(right string) bool {
		return slices.Contains(role.Permissions, right)
	})
}
