//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// A change sent with the version a record was read with is refused once
// somebody else has changed the record, rather than written over that change,
// and made when sent with no version - for each of the four records a form
// opens, over HTTP, so the handlers are seen handing the version on as well as
// the services checking it.
func TestAChangeOfAnOlderVersionIsRefusedOverHTTP(t *testing.T) {
	t.Parallel()

	_, admin, worker := startWithWorker(t)

	type versioned struct {
		ID      uint   `json:"id"`
		Version string `json:"version"`
	}

	changeTwice := func(as *client, at string, first, second map[string]any) {
		t.Helper()

		var opened versioned
		as.must(as.api(http.MethodGet, at, nil), http.StatusOK).Data(t, &opened)

		if opened.Version == "" {
			t.Fatalf("GET %s carries no version", at)
		}

		first["version"] = opened.Version

		var changed versioned
		as.must(as.api(http.MethodPut, at, first), http.StatusOK).Data(t, &changed)

		if changed.Version == "" || changed.Version == opened.Version {
			t.Errorf("PUT %s answered version %q after a change of %q", at, changed.Version, opened.Version)
		}

		second["version"] = opened.Version

		if stale := as.api(http.MethodPut, at, second); stale.Status != http.StatusConflict ||
			codeOf(stale) != "changedMeanwhile" {
			t.Errorf("PUT %s with the version the first change replaced answered %d %q, want 409 changedMeanwhile",
				at, stale.Status, codeOf(stale))
		}

		delete(second, "version")
		as.must(as.api(http.MethodPut, at, second), http.StatusOK)
	}

	var entry versioned
	worker.must(worker.api(http.MethodPost, "/timesheets", map[string]any{
		"date": "2026-08-03", "durationHours": 2,
	}), http.StatusCreated, http.StatusOK).Data(t, &entry)

	changeTwice(worker, path("/timesheets/", entry.ID),
		map[string]any{"description": "First"}, map[string]any{"durationHours": 3})

	var project versioned
	worker.must(worker.api(http.MethodPost, "/projects", map[string]any{
		"name": "Versioned", "startDate": "2026-08-01",
	}), http.StatusCreated, http.StatusOK).Data(t, &project)

	changeTwice(worker, path("/projects/", project.ID),
		map[string]any{"name": "Versioned, renamed"}, map[string]any{"budgetHours": 10})

	var account versioned
	admin.must(admin.api(http.MethodPost, "/users", map[string]any{
		"name": "Ida", "email": "ida@example.com", "role": "user",
	}), http.StatusCreated, http.StatusOK).Data(t, &account)

	changeTwice(admin, path("/users/", account.ID),
		map[string]any{"name": "Ida B."}, map[string]any{"email": "ida.b@example.com"})

	var role versioned
	admin.must(admin.api(http.MethodPost, "/roles", map[string]any{
		"name": "auditor", "permissions": []string{"timesheets:read:own"},
	}), http.StatusCreated, http.StatusOK).Data(t, &role)

	changeTwice(admin, path("/roles/", role.ID),
		map[string]any{"description": "First"}, map[string]any{"description": "Second"})
}
