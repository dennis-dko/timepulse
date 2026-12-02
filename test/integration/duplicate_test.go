//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

// codeOf is the code a refusal carries.
func codeOf(r response) string {
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}

	_ = json.Unmarshal(r.Body, &envelope)

	return envelope.Error.Code
}

// A second project of the same name is refused, for whoever already has one.
//
// A project is found by its name wherever somebody types one: in a file of
// projects, whose import matches its rows to projects by name, and in every
// list a booking chooses from. Two of the same name are two the import cannot
// tell apart - it edited whichever it met last - and two lines in a list that
// read the same. Another account's project of that name is theirs, and changes
// nothing.
func TestASecondProjectOfTheSameNameIsRefused(t *testing.T) {
	t.Parallel()

	a, admin, worker := startWithWorker(t)

	var portal, intranet projectResponse

	worker.must(worker.api(http.MethodPost, "/projects", map[string]any{
		"name": "Portal", "startDate": "2026-08-01",
	}), http.StatusCreated, http.StatusOK).Data(t, &portal)

	for _, name := range []string{"Portal", "portal", " Portal "} {
		r := worker.api(http.MethodPost, "/projects", map[string]any{"name": name, "startDate": "2026-08-01"})

		if r.Status != http.StatusConflict || codeOf(r) != "projectNameTaken" {
			t.Errorf("a second project named %q was answered %d %s, want 409 projectNameTaken", name, r.Status, codeOf(r))
		}
	}

	worker.must(worker.api(http.MethodPost, "/projects", map[string]any{
		"name": "Intranet", "startDate": "2026-08-01",
	}), http.StatusCreated, http.StatusOK).Data(t, &intranet)

	if r := worker.api(http.MethodPut, path("/projects/", intranet.ID), map[string]any{"name": "PORTAL"}); r.Status != http.StatusConflict || codeOf(r) != "projectNameTaken" {
		t.Errorf("renaming a project to the name of another was answered %d %s, want 409 projectNameTaken", r.Status, codeOf(r))
	}

	worker.must(worker.api(http.MethodPut, path("/projects/", portal.ID), map[string]any{
		"name": "Portal", "description": "the same name, kept",
	}), http.StatusOK)

	colleague := a.signInAsUser(admin, "Colleague", "colleague@example.com")

	colleague.must(colleague.api(http.MethodPost, "/projects", map[string]any{
		"name": "Portal", "startDate": "2026-08-01",
	}), http.StatusCreated, http.StatusOK)
}
