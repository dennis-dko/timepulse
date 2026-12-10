//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// versioned is the id and the version of whatever a form opens.
type versioned struct {
	ID      uint   `json:"id"`
	Version string `json:"version"`
}

// changeTwice reads a version at read, saves a change with it at write, and
// then a second change with the version the first replaced: refused as
// changedMeanwhile, and made when sent again with no version.
func changeTwice(t *testing.T, as *client, read, write string, first, second map[string]any) {
	t.Helper()

	var opened versioned
	as.must(as.api(http.MethodGet, read, nil), http.StatusOK).Data(t, &opened)

	if opened.Version == "" {
		t.Fatalf("GET %s carries no version", read)
	}

	first["version"] = opened.Version

	var changed versioned
	as.must(as.api(http.MethodPut, write, first), http.StatusOK).Data(t, &changed)

	if changed.Version == "" || changed.Version == opened.Version {
		t.Errorf("PUT %s answered version %q after a change of %q", write, changed.Version, opened.Version)
	}

	second["version"] = opened.Version

	if stale := as.api(http.MethodPut, write, second); stale.Status != http.StatusConflict ||
		codeOf(stale) != "changedMeanwhile" {
		t.Errorf("PUT %s with the version the first change replaced answered %d %q, want 409 changedMeanwhile",
			write, stale.Status, codeOf(stale))
	}

	delete(second, "version")
	as.must(as.api(http.MethodPut, write, second), http.StatusOK)
}

// A change sent with the version a record was read with is refused once
// somebody else has changed the record, rather than written over that change,
// and made when sent with no version - for each of the four records a form
// opens, over HTTP, so the handlers are seen handing the version on as well as
// the services checking it.
func TestAChangeOfAnOlderVersionIsRefusedOverHTTP(t *testing.T) {
	t.Parallel()

	_, admin, worker := startWithWorker(t)

	var entry versioned
	worker.must(worker.api(http.MethodPost, "/timesheets", map[string]any{
		"date": "2026-08-03", "durationHours": 2,
	}), http.StatusCreated, http.StatusOK).Data(t, &entry)

	at := path("/timesheets/", entry.ID)
	changeTwice(t, worker, at, at, map[string]any{"description": "First"}, map[string]any{"durationHours": 3})

	var project versioned
	worker.must(worker.api(http.MethodPost, "/projects", map[string]any{
		"name": "Versioned", "startDate": "2026-08-01",
	}), http.StatusCreated, http.StatusOK).Data(t, &project)

	at = path("/projects/", project.ID)
	changeTwice(t, worker, at, at, map[string]any{"name": "Versioned, renamed"}, map[string]any{"budgetHours": 10})

	var account versioned
	admin.must(admin.api(http.MethodPost, "/users", map[string]any{
		"name": "Ida", "email": "ida@example.com", "role": "user",
	}), http.StatusCreated, http.StatusOK).Data(t, &account)

	at = path("/users/", account.ID)
	changeTwice(t, admin, at, at, map[string]any{"name": "Ida B."}, map[string]any{"email": "ida.b@example.com"})

	var role versioned
	admin.must(admin.api(http.MethodPost, "/roles", map[string]any{
		"name": "auditor", "permissions": []string{"timesheets:read:own"},
	}), http.StatusCreated, http.StatusOK).Data(t, &role)

	at = path("/roles/", role.ID)
	changeTwice(t, admin, at, at, map[string]any{"description": "First"}, map[string]any{"description": "Second"})
}

// The same for the settings cards that hold more than one value, each read
// where its card reads it: a save made on a card filled before somebody else
// saved it is refused rather than putting back every value they changed.
func TestASaveOfAnOlderVersionOfACardIsRefusedOverHTTP(t *testing.T) {
	t.Parallel()

	_, admin, _ := startWithWorker(t)

	for _, card := range []struct {
		read, write   string
		first, second map[string]any
	}{
		{"/maintenance", "/settings/maintenance",
			map[string]any{"enabled": false, "message": "Back at two"},
			map[string]any{"enabled": false, "message": "Back at three"}},
		{"/settings/operational", "/settings/operational",
			map[string]any{"maxDailyHours": 9}, map[string]any{"maxDailyHours": 10}},
		{"/settings/telemetry", "/settings/telemetry",
			map[string]any{"logLevel": "INFO"}, map[string]any{"logLevel": "WARN"}},
		{"/settings/openid", "/settings/openid",
			map[string]any{"enabled": false, "clientId": "first"},
			map[string]any{"enabled": false, "clientId": "second"}},
		{"/settings/ldap", "/settings/ldap",
			map[string]any{"enabled": false, "host": "first.example.com", "port": 389},
			map[string]any{"enabled": false, "host": "second.example.com", "port": 389}},
		{"/settings/backups", "/settings/backups/plan",
			map[string]any{"schedule": "", "keep": 7}, map[string]any{"schedule": "", "keep": 8}},
	} {
		changeTwice(t, admin, card.read, card.write, card.first, card.second)
	}
}
