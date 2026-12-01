//go:build browser

package browser

import (
	"fmt"
	"testing"

	"github.com/chromedp/chromedp"
)

// A correction opened from a list opens its form over the screen.
//
// Asked for by the maintainer on 2026-12-01, after the import's window: popups
// like it wherever they make sense. The form that corrects a project, an
// account, a role or a time entry stood elsewhere on its screen - the time
// entries' on another tab - so correcting a row took somebody away from the list
// they were working through. It opens over the list now, as the same form, and
// goes back to its place once the correction is saved or given up.

// popupOf reads where a form stands: whether it is in a form popup, whether that
// covers the window as a modal dialog, and the id of the element it stands in.
type popupOf struct {
	InPopup bool   `json:"inPopup"`
	Covers  bool   `json:"covers"`
	Modal   bool   `json:"modal"`
	Parent  string `json:"parent"`
}

func (p *page) whereFormStands(form string) popupOf {
	p.t.Helper()

	var where popupOf

	p.evalJSON(fmt.Sprintf(`JSON.stringify((() => {
		const form = document.querySelector(%q);
		const overlay = form.closest('.form-overlay');
		const r = overlay ? overlay.getBoundingClientRect() : null;
		const dialog = form.closest('[role="dialog"]');

		return {
			inPopup: Boolean(overlay),
			covers: Boolean(r) && r.left <= 0 && r.top <= 0 && r.right >= innerWidth && r.bottom >= innerHeight,
			modal: Boolean(dialog) && dialog.getAttribute('aria-modal') === 'true',
			parent: form.parentElement.id || form.parentElement.className,
		};
	})())`, form), &where)

	return where
}

func TestACorrectionOpensOverTheListItWasOpenedFrom(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	for _, name := range []string{"Attic", "Cellar"} {
		if status := p.askThePage("POST", "/projects",
			fmt.Sprintf(`JSON.stringify({ name: %q, startDate: '2026-09-01' })`, name)); status != "201" {
			t.Fatalf("creating %s answered %s", name, status)
		}
	}

	p.run("open the projects", p.click(`.tab[data-view="projects"]`), chromedp.Evaluate(`refreshAll()`, nil))
	p.waitForRows("#table-projects tbody tr", 2)

	home := p.whereFormStands("#form-project")

	p.run("correct a project", p.click(`#table-projects tbody tr:first-child [data-action="edit"]`))

	if where := p.whereFormStands("#form-project"); !where.InPopup || !where.Covers || !where.Modal {
		t.Errorf("the project's correction stands %+v, want in a modal popup covering the window", where)
	}

	// Escape gives it up, and the form goes back where it stood.
	p.run("give it up", chromedp.KeyEvent("\u001b"))

	if where := p.whereFormStands("#form-project"); where.InPopup || where.Parent != home.Parent {
		t.Errorf("after Escape the form stands %+v, want back in %q", where, home.Parent)
	}

	// Saved, it goes back too, and the list says what was saved.
	p.run("correct it again", p.click(`#table-projects tbody tr:first-child [data-action="edit"]`),
		chromedp.SetValue(`#form-project input[name="name"]`, "Loft", chromedp.ByQuery),
		p.click(`#project-submit`))
	p.waitForText("#table-projects tbody", "Loft")

	if where := p.whereFormStands("#form-project"); where.InPopup {
		t.Errorf("after saving the form still stands %+v", where)
	}

	// A time entry's correction no longer takes the list's tab away.
	if status := p.askThePage("POST", "/timesheets",
		`JSON.stringify({ date: '2026-08-03', durationHours: 2, description: 'Planning' })`); status != "201" {
		t.Fatalf("booking answered %s", status)
	}

	p.run("open the entries", p.click(`.tab[data-view="timesheets"]`),
		p.click(`#timesheets-tabs [data-card-tab="entries"]`),
		chromedp.Evaluate(`loadTimesheets()`, nil))
	p.waitForText("#table-timesheets tbody", "Planning")
	p.run("correct the entry", p.click(`#table-timesheets tbody tr:first-child .actions button.link:not(.danger)`))

	if where := p.whereFormStands("#form-timesheet"); !where.InPopup || !where.Covers {
		t.Errorf("the entry's correction stands %+v, want in a popup covering the window", where)
	}

	if tab := p.attr(`#timesheets-tabs [data-card-tab="entries"]`, "aria-selected"); tab != "true" {
		t.Errorf("correcting an entry left the list's tab: its tab is selected %q", tab)
	}

	p.run("give it up", p.click("#timesheet-cancel"))

	if where := p.whereFormStands("#form-timesheet"); where.InPopup {
		t.Errorf("after its own cancel the entry's form still stands %+v", where)
	}
}
