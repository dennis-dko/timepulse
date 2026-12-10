package service_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dennis-dko/timepulse/internal/application/v1/service"
	"github.com/dennis-dko/timepulse/internal/domain/model"
	"github.com/dennis-dko/timepulse/internal/domain/repository"
	domainservice "github.com/dennis-dko/timepulse/internal/domain/service"
	"github.com/dennis-dko/timepulse/internal/support/security"
)

// heldAccountReads holds every read of one account until a second such read
// has come or a moment has passed, so two changes at once each start from the
// account as it was before either wrote.
type heldAccountReads struct {
	repository.UserRepository

	id    uint
	reads atomic.Int32
	both  chan struct{}
}

func holdAccountReadsOf(f *fixture) *heldAccountReads {
	return &heldAccountReads{UserRepository: f.userRepo, id: f.userID, both: make(chan struct{})}
}

func (r *heldAccountReads) GetByID(ctx context.Context, id uint) (*model.User, error) {
	user, err := r.UserRepository.GetByID(ctx, id)

	if id != r.id {
		return user, err
	}

	if r.reads.Add(1) == 2 {
		close(r.both)
	}

	select {
	case <-r.both:
	case <-time.After(300 * time.Millisecond):
	}

	return user, err
}

// A new role and a new password given to one account at the same moment are
// both what the account has afterwards.
//
// Each was written as the whole account read before either had landed, so the
// second write put the first one's field back as it had been: a demotion undone
// by its owner changing their password, or a password that went on opening the
// account after it had been replaced.
func TestARoleAndAPasswordChangedAtOnceKeepBoth(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	if err := f.auth.SetPassword(ctx, f.userID, "the-old-password-1"); err != nil {
		t.Fatalf("give the account a password: %v", err)
	}

	held := holdAccountReadsOf(f)
	roles := domainservice.NewUserDomainService(held, f.roleRepo)
	auth := service.NewAuthService(held, f.roleRepo)

	var turn atomic.Int32

	answers := atOnce(func() error {
		if turn.Add(1) == 1 {
			_, err := roles.AssignRoleToUser(ctx, f.userID, model.RoleManager)

			return err
		}

		return auth.ChangePassword(ctx, f.userID, "the-old-password-1", "the-new-password-2")
	})

	for _, err := range answers {
		if err != nil {
			t.Fatalf("change the account: %v", err)
		}
	}

	user, err := f.userRepo.GetByID(ctx, f.userID)
	if err != nil {
		t.Fatalf("read the account: %v", err)
	}

	if user.RoleName != model.RoleManager {
		t.Errorf("the account's role is %q, want %q", user.RoleName, model.RoleManager)
	}

	if !security.VerifyPassword(user.PasswordHash, "the-new-password-2") {
		t.Error("the new password does not open the account")
	}

	if security.VerifyPassword(user.PasswordHash, "the-old-password-1") {
		t.Error("the replaced password still opens the account")
	}
}
