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

// A template saved again is said to be kept already.
//
// The second save was always answered with the template already kept rather than
// a second one, but in words nobody could tell from the first answer: the page
// said "Saved as a template" both times, and somebody who saved a template they
// had just chosen from the list believed they now had two. The maintainer asked
// on 2026-12-02 to be told it is there already.
func TestATemplateSavedAgainSaysItWasAlreadyKept(t *testing.T) {
	t.Parallel()

	_, _, worker := startWithWorker(t)

	daily := map[string]any{"durationHours": 0.25, "description": "Daily"}

	var first, again struct {
		ID          uint `json:"id"`
		AlreadyKept bool `json:"alreadyKept"`
	}

	worker.must(worker.api(http.MethodPost, "/me/templates", daily), http.StatusCreated, http.StatusOK).Data(t, &first)
	worker.must(worker.api(http.MethodPost, "/me/templates", daily), http.StatusCreated, http.StatusOK).Data(t, &again)

	if first.AlreadyKept {
		t.Error("the first save of a template says it was kept already")
	}

	if !again.AlreadyKept || again.ID != first.ID {
		t.Errorf("the same template saved again answered %+v, want template %d said to be kept already", again, first.ID)
	}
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

// The same entry on the same day is asked about before it is booked again.
//
// Two equal hours on one day can be true, so a twin is not refused outright:
// the interface asks for the check and is told when the day already holds the
// same project, hours and description, and books it once somebody says so -
// and a caller that does not ask books as it always did.
func TestATwinEntryIsAskedAboutBeforeItIsBooked(t *testing.T) {
	t.Parallel()

	_, _, worker := startWithWorker(t)

	var portal projectResponse

	worker.must(worker.api(http.MethodPost, "/projects", map[string]any{
		"name": "Portal", "startDate": "2026-08-01",
	}), http.StatusCreated, http.StatusOK).Data(t, &portal)

	entry := func(description string, check bool) map[string]any {
		return map[string]any{
			"projectId": portal.ID, "date": "2026-08-03", "durationHours": 1.5,
			"description": description, "checkDuplicate": check,
		}
	}

	worker.must(worker.api(http.MethodPost, "/timesheets", entry("Release", true)), http.StatusCreated, http.StatusOK)

	if r := worker.api(http.MethodPost, "/timesheets", entry("Release", true)); r.Status != http.StatusConflict || codeOf(r) != "entryExists" {
		t.Errorf("booking the same entry again with the check was answered %d %s, want 409 entryExists", r.Status, codeOf(r))
	}

	worker.must(worker.api(http.MethodPost, "/timesheets", entry("Review", true)), http.StatusCreated, http.StatusOK)
	worker.must(worker.api(http.MethodPost, "/timesheets", entry("Release", false)), http.StatusCreated, http.StatusOK)

	var day listOf[map[string]any]

	worker.must(worker.api(http.MethodGet, "/timesheets?startDate=2026-08-03&endDate=2026-08-03", nil), http.StatusOK).Data(t, &day)

	if len(day.Items) != 3 {
		t.Errorf("the day holds %d entries, want 3: the first, the other description and the twin booked on purpose", len(day.Items))
	}
}
