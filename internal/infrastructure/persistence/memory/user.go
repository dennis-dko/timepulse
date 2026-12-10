package memory

import (
	"context"
	"fmt"
	"strings"

	"github.com/dennis-dko/timepulse/internal/domain/model"
	"github.com/dennis-dko/timepulse/internal/domain/repository"
	"github.com/dennis-dko/timepulse/internal/support/apperror"
)

// UserRepository is an in-memory repository.UserRepository.
type UserRepository struct {
	store *store[model.User]

	// roles resolves the role name on read. The SQL repository does this with
	// a join; without it here the two implementations would disagree and
	// tests against this one would give false confidence.
	roles *RoleRepository
}

// NewUserRepository creates an empty in-memory user repository.
func NewUserRepository() *UserRepository {
	return &UserRepository{store: newStore[model.User]("user")}
}

var _ repository.UserRepository = (*UserRepository)(nil)

// withRoleName fills in the display name for the user's role.
func (r *UserRepository) withRoleName(user *model.User) *model.User {
	if user == nil || r.roles == nil || user.RoleID == 0 {
		return user
	}

	if role, err := r.roles.store.get(user.RoleID); err == nil {
		user.RoleName = role.Name
	}

	return user
}

func (r *UserRepository) Save(_ context.Context, user *model.User) (*model.User, error) {
	r.store.mu.RLock()
	for _, existing := range r.store.items {
		if existing.Email == user.Email {
			r.store.mu.RUnlock()

			return nil, apperror.Conflictf("a user with email %q already exists", user.Email).
				WithCode("emailTaken", user.Email)
		}
	}
	r.store.mu.RUnlock()

	return r.withRoleName(r.store.add(user, func(u *model.User, id uint) { u.ID = id })), nil
}

func (r *UserRepository) GetByID(_ context.Context, id uint) (*model.User, error) {
	user, err := r.store.get(id)
	if err != nil {
		return nil, err
	}

	return r.withRoleName(user), nil
}

func (r *UserRepository) GetByEmail(_ context.Context, email string) (*model.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	for _, user := range r.store.items {
		if strings.EqualFold(user.Email, email) {
			found := *user

			return r.withRoleName(&found), nil
		}
	}

	return nil, apperror.NotFound("user", email)
}

func (r *UserRepository) GetByExternalID(_ context.Context, externalID string) (*model.User, error) {
	if externalID == "" {
		return nil, apperror.NotFound("user", "")
	}

	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	for _, user := range r.store.items {
		if user.ExternalID == externalID {
			found := *user

			return r.withRoleName(&found), nil
		}
	}

	return nil, apperror.NotFound("user", externalID)
}

// ForgetExternalIDs clears every recorded identifier under one lock, as the SQL
// repository does in one statement.
func (r *UserRepository) ForgetExternalIDs(_ context.Context) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()

	for _, user := range r.store.items {
		user.ExternalID = ""
	}

	return nil
}

func (r *UserRepository) GetAll(_ context.Context) ([]*model.User, error) {
	users := r.store.all()
	for _, user := range users {
		r.withRoleName(user)
	}

	return users, nil
}

func (r *UserRepository) Update(_ context.Context, user *model.User) (*model.User, error) {
	current, err := r.store.get(user.ID)
	if err != nil {
		return nil, err
	}

	// Whether the account may be used is SetAccess's alone, as in SQL: an update
	// carrying a row read before a deactivation must not undo it.
	next := *user
	next.DeactivatedAt, next.LockedUntil = copyOf(current.DeactivatedAt), copyOf(current.LockedUntil)
	next.DeactivatedByDirectory = current.DeactivatedByDirectory

	updated, err := r.store.update(user.ID, &next)
	if err != nil {
		return nil, err
	}

	return r.withRoleName(updated), nil
}

func (r *UserRepository) SetAccess(_ context.Context, user *model.User) error {
	current, err := r.store.get(user.ID)
	if err != nil {
		return err
	}

	current.DeactivatedAt, current.LockedUntil = copyOf(user.DeactivatedAt), copyOf(user.LockedUntil)
	current.DeactivatedByDirectory = user.DeactivatedByDirectory

	_, err = r.store.update(user.ID, current)

	return err
}

// SetPreference writes one field, which in memory means changing it on the stored
// record rather than replacing the record.
//
// The distinction matters here as much as in SQL: the tests that drive the services
// through this store are the ones that would otherwise pass while the real
// repository loses a concurrent change.
func (r *UserRepository) SetPreference(
	_ context.Context,
	id uint,
	field repository.Preference,
	value string,
) error {
	current, err := r.store.get(id)
	if err != nil {
		return err
	}

	switch field {
	case repository.PreferenceTourSeen:
		current.TourSeen = value == "true"
	case repository.PreferenceLanguage:
		current.Language = value
	case repository.PreferenceTimezone:
		current.Timezone = value
	case repository.PreferenceTheme:
		current.Theme = value
	case repository.PreferenceHolidayPlace:
		current.HolidayPlace = value
	case repository.PreferenceDashboard:
		current.Dashboard = model.DashboardOf(value)
	default:
		return fmt.Errorf("unknown user preference %d", field)
	}

	_, err = r.store.update(id, current)

	return err
}

// SetTOTP writes the second factor's two fields, leaving the rest as they are.
func (r *UserRepository) SetTOTP(_ context.Context, id uint, secret string, enabled bool) error {
	current, err := r.store.get(id)
	if err != nil {
		return err
	}

	current.TOTPSecret, current.TOTPEnabled = secret, enabled

	_, err = r.store.update(id, current)

	return err
}

func (r *UserRepository) SetBalanceLimits(_ context.Context, id uint, upper, lower *float64) error {
	current, err := r.store.get(id)
	if err != nil {
		return err
	}

	current.BalanceUpperLimit, current.BalanceLowerLimit = copyOf(upper), copyOf(lower)

	_, err = r.store.update(id, current)

	return err
}

func (r *UserRepository) SetReminders(_ context.Context, id uint, skipUnbooked bool, timerAlertHours *int) error {
	current, err := r.store.get(id)
	if err != nil {
		return err
	}

	current.SkipUnbookedReminder, current.TimerAlertHours = skipUnbooked, copyOf(timerAlertHours)

	_, err = r.store.update(id, current)

	return err
}

// copyOf is a pointer to a copy, so a caller changing the value it passed in later
// does not reach into what was stored - which no SQL database would let it do.
func copyOf[T any](value *T) *T {
	if value == nil {
		return nil
	}

	kept := *value

	return &kept
}

func (r *UserRepository) Delete(_ context.Context, id uint) error {
	return r.store.delete(id)
}
