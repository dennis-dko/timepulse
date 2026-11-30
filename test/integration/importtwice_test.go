//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/dennis-dko/timepulse/internal/domain/model"
	"github.com/dennis-dko/timepulse/internal/support/spreadsheet"
)

// A file that says the same thing twice.
//
// Asked about by the maintainer on 2026-11-30: whether a row repeated in the
// file is shown, as one recorded already is. It was not. A project, a role or
// an account is matched by its name or its address, so two rows naming the same
// one cannot both be written: two rows for a new project were previewed as two
// new projects and written as two of the same name, the second hidden behind
// the first from every later import; two for a new role were previewed as fine
// and stopped the import half-way, at the second, on the name being taken. The
// later row is refused now and says which row named it first.

func TestARowNamingWhatAnEarlierRowNamesIsRefused(t *testing.T) {
	t.Parallel()

	a, admin, worker := startWithWorker(t)
	a.signInAsUser(admin, "Olaf", "olaf@example.com")

	projects, err := spreadsheet.WriteProjects("", []spreadsheet.ProjectRow{
		{Name: "Attic", StartDate: mustDay(t, "2026-09-01"), Status: "active"},
		{Name: "Cellar", StartDate: mustDay(t, "2026-09-01"), Status: "active"},
		{Name: "attic", Description: "the second word on it", StartDate: mustDay(t, "2026-09-02"), Status: "active"},
	})
	if err != nil {
		t.Fatalf("building the projects workbook: %v", err)
	}

	roles, err := spreadsheet.WriteRoles("", model.AllPermissions(), []spreadsheet.RoleRow{
		{Name: "Auditor", Description: "reads projects", Granted: []string{model.PermProjectRead}},
		{Name: "Auditor", Description: "reads reports", Granted: []string{model.PermReportReadOwn}},
	})
	if err != nil {
		t.Fatalf("building the roles workbook: %v", err)
	}

	people, err := spreadsheet.WriteUsers("", []spreadsheet.UserRow{
		{Name: "Olaf Larsen", Email: "olaf@example.com", Role: "user"},
		{Name: "Olaf L.", Email: "Olaf@Example.com", Role: "user"},
	})
	if err != nil {
		t.Fatalf("building the accounts workbook: %v", err)
	}

	for _, file := range []struct {
		what     string
		who      *client
		path     string
		book     []byte
		repeated int
		states   map[int]string
	}{
		{"the projects", worker, "/projects/import", projects, 4,
			map[int]string{2: "new", 3: "new", 4: "refused: duplicateInFile"}},
		{"the roles", admin, "/roles/import", roles, 3,
			map[int]string{2: "new", 3: "refused: duplicateInFile"}},
		{"the accounts", admin, "/users/import", people, 3,
			map[int]string{2: "changes", 3: "refused: duplicateInFile"}},
	} {
		preview, r := importChoosing(t, file.who, file.path, file.book, "true", "")
		if !accepted(r.Status) {
			t.Fatalf("previewing %s: status %d, body %.300q", file.what, r.Status, r.Body)
		}

		expectStates(t, file.what, statesOf(preview), file.states)

		// Without a choice the file is refused whole, as any file with a refused
		// row is, rather than written twice over.
		if _, r := importChoosing(t, file.who, file.path, file.book, "false", ""); r.Status != http.StatusConflict {
			t.Errorf("%s: importing the file with its repeated row answered %d, want %d",
				file.what, r.Status, http.StatusConflict)
		}
	}

	written, r := importChoosing(t, worker, "/projects/import", projects, "false", "4")
	if !accepted(r.Status) {
		t.Fatalf("importing the projects with the repeated row left out: status %d, body %.300q", r.Status, r.Body)
	}

	if written.Imported != 2 {
		t.Errorf("wrote %d projects, want the two the file names", written.Imported)
	}

	var listed listOf[projectResponse]

	worker.must(worker.api(http.MethodGet, "/projects", nil), http.StatusOK).Data(t, &listed)

	attics := 0

	for _, project := range listed.Items {
		if project.Name == "Attic" || project.Name == "attic" {
			attics++
		}
	}

	if attics != 1 {
		t.Errorf("the worker has %d projects called Attic, want one", attics)
	}
}
