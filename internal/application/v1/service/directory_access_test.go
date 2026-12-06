package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/dennis-dko/timepulse/internal/application/v1/service"
	"github.com/dennis-dko/timepulse/internal/domain/model"
)

// switchedOffByTheDirectory takes an account out of use as a run does for an
// entry Active Directory switched off.
func switchedOffByTheDirectory(t *testing.T, f *fixture, id uint) {
	t.Helper()

	since := time.Now().Add(-time.Hour)

	if err := f.userRepo.SetAccess(context.Background(), &model.User{
		ID: id, DeactivatedAt: &since, DeactivatedByDirectory: true,
	}); err != nil {
		t.Fatalf("switch account %d off: %v", id, err)
	}
}

// standing is how an account stands now, and whether the directory put it so.
func standing(t *testing.T, f *fixture, id uint) (model.Access, bool) {
	t.Helper()

	user, err := f.userRepo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("read account %d: %v", id, err)
	}

	return user.AccessAt(time.Now()), user.DeactivatedByDirectory
}

// named reports whether a run's list names the account.
func named(accounts []service.SyncAccount, id uint) bool {
	for _, account := range accounts {
		if account.UserID == id {
			return true
		}
	}

	return false
}

// A run takes out of use the accounts Active Directory has switched off, so that
// their sessions, tokens and calendars stop as their sign-in already has - and a
// preview only says it would.
//
// Asked for by the maintainer on 2026-12-06: switched off in the directory, an
// account was neither deleted nor taken out of use here, and everything that
// needs no new sign-in went on working.
func TestARunTakesOutOfUseWhatTheDirectorySwitchedOff(t *testing.T) {
	f := newSyncFixture(t, 1)
	off := externalUser(t, f.fixture, "off@example.com")

	f.directory.users = []service.ExternalUser{
		{Email: "off@example.com", Disabled: true},
		{Email: "somebody@example.com"},
	}

	preview, err := f.sync.Preview(context.Background())
	if err != nil {
		t.Fatalf("preview: %v", err)
	}

	if !named(preview.SwitchedOff, off) {
		t.Errorf("the preview does not say it would take the switched-off account out of use: %+v", preview.SwitchedOff)
	}

	if access, _ := standing(t, f.fixture, off); access != model.AccessActive {
		t.Errorf("the preview took the account out of use: it stands %q", access)
	}

	report, err := f.sync.Sync(context.Background())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}

	if !named(report.SwitchedOff, off) {
		t.Errorf("the run does not name the switched-off account: %+v", report.SwitchedOff)
	}

	if access, byDirectory := standing(t, f.fixture, off); access != model.AccessDeactivated || !byDirectory {
		t.Errorf("after the run the account stands %q, by the directory %v; want deactivated by it", access, byDirectory)
	}

	if len(report.Deleted) != 0 {
		t.Errorf("the run deleted %+v, where switching off deletes nobody", report.Deleted)
	}
}

// Switched on again, the account a run took out of use is put back - and one an
// administrator took out of use stays out, whatever the directory says.
func TestARunPutsBackOnlyWhatTheDirectoryTookOutOfUse(t *testing.T) {
	f := newSyncFixture(t, 1)
	back := externalUser(t, f.fixture, "back@example.com")
	kept := externalUser(t, f.fixture, "kept@example.com")

	switchedOffByTheDirectory(t, f.fixture, back)
	takeOutOfUse(t, f.fixture, kept, nil)

	f.directory.users = []service.ExternalUser{{Email: "back@example.com"}, {Email: "kept@example.com"}}

	report, err := f.sync.Sync(context.Background())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}

	if !named(report.SwitchedOn, back) || named(report.SwitchedOn, kept) {
		t.Errorf("the run put back %+v; want the account the directory took out of use and not the other",
			report.SwitchedOn)
	}

	if access, byDirectory := standing(t, f.fixture, back); access != model.AccessActive || byDirectory {
		t.Errorf("the account switched on again stands %q, by the directory %v; want in use", access, byDirectory)
	}

	if access, _ := standing(t, f.fixture, kept); access != model.AccessDeactivated {
		t.Errorf("the account an administrator deactivated stands %q after the run", access)
	}
}

// An account the directory took out of use has left once its entry is gone, as
// an entry gone always meant: only an administrator's deactivation keeps the
// hours - and nobody is brought in whom the directory has switched off.
func TestTheDirectoriesOwnDeactivationDoesNotOutliveItsEntry(t *testing.T) {
	f := newSyncFixture(t, 1)
	left := externalUser(t, f.fixture, "left@example.com")

	switchedOffByTheDirectory(t, f.fixture, left)

	f.directory.users = []service.ExternalUser{
		{Email: "somebody@example.com"},
		{Email: "switched.off@example.com", Disabled: true},
	}

	report, err := f.sync.Sync(context.Background())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}

	deleted := false

	for _, d := range report.Deleted {
		deleted = deleted || d.UserID == left
	}

	if !deleted {
		t.Errorf("an account the directory took out of use outlived its entry: deleted %+v", report.Deleted)
	}

	for _, created := range report.Created {
		if created == "switched.off@example.com" {
			t.Error("the run brought in somebody the directory has switched off")
		}
	}
}

// A sign-in puts back an account a run took out of use once the directory has
// switched it on again - it has just accepted the password - rather than leaving
// its owner refused until the next run; an administrator's deactivation it does
// not touch.
func TestASignInPutsBackWhatTheDirectorySwitchedOnAgain(t *testing.T) {
	f, sessions := newSessionFixture(t, &service.ExternalUser{ID: "uuid-back", Email: "back@example.com"})
	ctx := context.Background()

	if _, err := sessions.Login(ctx, "back@example.com", "the-directory-password", ""); err != nil {
		t.Fatalf("first sign-in: %v", err)
	}

	account, err := f.userRepo.GetByEmail(ctx, "back@example.com")
	if err != nil {
		t.Fatalf("the directory account was not created: %v", err)
	}

	switchedOffByTheDirectory(t, f, account.ID)

	if _, err := sessions.Login(ctx, "back@example.com", "the-directory-password", ""); err != nil {
		t.Errorf("the account switched on again in the directory could not sign in: %v", err)
	}

	if access, byDirectory := standing(t, f, account.ID); access != model.AccessActive || byDirectory {
		t.Errorf("after the sign-in the account stands %q, by the directory %v; want in use", access, byDirectory)
	}

	takeOutOfUse(t, f, account.ID, nil)

	_, err = sessions.Login(ctx, "back@example.com", "the-directory-password", "")
	if code, _ := refusalOf(err); code != "accountDeactivated" {
		t.Errorf("an administrator's deactivation was answered %v at the sign-in, want accountDeactivated", err)
	}
}

// A session opened before the directory switched an account off does not come
// back with the account, whoever puts it back: its owner signs in again. The
// administrator's route ends the sessions of an account it takes out of use for
// the same reason - one outliving the account's return would let somebody back
// in without signing in - and a run is the same change made by the directory.
func TestASessionDoesNotComeBackWithAnAccountTheDirectorySwitchedOff(t *testing.T) {
	f := newSyncFixture(t, 1)
	ctx := context.Background()

	byTheDirectory := externalUser(t, f.fixture, "directory.back@example.com")
	byAnAdministrator := externalUser(t, f.fixture, "admin.back@example.com")
	opened := map[uint]string{}

	for _, id := range []uint{byTheDirectory, byAnAdministrator} {
		user, err := f.userRepo.GetByID(ctx, id)
		if err != nil {
			t.Fatalf("read account %d: %v", id, err)
		}

		session, err := f.sessions.OpenSession(ctx, user)
		if err != nil {
			t.Fatalf("open a session for account %d: %v", id, err)
		}

		opened[id] = session.Token
	}

	f.directory.users = []service.ExternalUser{
		{Email: "directory.back@example.com", Disabled: true},
		{Email: "admin.back@example.com", Disabled: true},
	}

	if _, err := f.sync.Sync(ctx); err != nil {
		t.Fatalf("the run switching both off: %v", err)
	}

	f.directory.users[0].Disabled = false

	report, err := f.sync.Sync(ctx)
	if err != nil {
		t.Fatalf("the run switching one on again: %v", err)
	}

	if !named(report.SwitchedOn, byTheDirectory) {
		t.Fatalf("the run did not put back the account switched on again: %+v", report.SwitchedOn)
	}

	actor, err := f.userRepo.GetByID(ctx, f.userID)
	if err != nil {
		t.Fatalf("read the administrator: %v", err)
	}

	if _, err := f.userDomain.SetAccess(ctx, actor, byAnAdministrator, model.AccessActive, nil, "UTC"); err != nil {
		t.Fatalf("an administrator putting the other back: %v", err)
	}

	for id, who := range map[uint]string{byTheDirectory: "the directory", byAnAdministrator: "an administrator"} {
		if _, err := f.sessions.Resolve(ctx, opened[id]); err == nil {
			t.Errorf("a session opened before the directory switched the account off let its owner back in "+
				"once %s put it back", who)
		}
	}
}
