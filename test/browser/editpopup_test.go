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

// startCreating presses the button on a list's card that opens the form adding
// to that list, and waits for the form in its window. Since 2026-12-01 the forms
// that create a project, an account or a role stand nowhere else.
func (p *page) startCreating(kind string) chromedp.Action {
	return chromedp.Tasks{
		p.click("#" + kind + "-new"),
		chromedp.WaitVisible("#form-"+kind, chromedp.ByID),
	}
}

// Creating a project, an account or a role opens its form over the list, from
// a button on the list's card.
//
// Asked for by the maintainer on 2026-12-01, from pictures of both: the form
// stood above the list and pushed it half off the screen. The form is not on
// the screen until the button is pressed, opens in a window with a way out
// that says Cancel, and goes once the record is made, which the list then
// shows.
func TestCreatingOpensOverTheListFromItsCard(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()

	for _, kind := range []string{"user", "role"} {
		p.showView(kind + "s")

		if p.visible("#form-" + kind) {
			t.Errorf("the form that creates a %s stands on its screen before anything was pressed", kind)
		}

		p.run("start a new "+kind, p.startCreating(kind))

		if where := p.whereFormStands("#form-" + kind); !where.InPopup || !where.Modal {
			t.Errorf("the form that creates a %s stands %+v, want it in a window over the screen", kind, where)
		}

		p.run("give it up", p.click("#form-"+kind+` button.link[id$="-cancel"], #form-`+kind+` #role-reset`))
		p.waitGone("#form-" + kind)
	}

	p.becomeWorker()
	p.showView("projects")

	if p.visible("#form-project") {
		t.Error("the form that creates a project stands on its screen before anything was pressed")
	}

	p.run("start a new project", p.startCreating("project"))

	var said struct {
		Title  string `json:"title"`
		Cancel string `json:"cancel"`
	}

	p.evalJSON(`JSON.stringify({
		title: document.querySelector('#project-form-title').textContent.trim(),
		cancel: document.querySelector('#project-cancel').offsetParent ? document.querySelector('#project-cancel').textContent.trim() : '',
	})`, &said)

	if said.Title != "Create project" || said.Cancel != "Cancel" {
		t.Errorf("the window says %q with the way out %q, want \"Create project\" and \"Cancel\"", said.Title, said.Cancel)
	}

	p.run("make one", chromedp.SendKeys(`#form-project input[name="name"]`, "Dachsanierung", chromedp.ByQuery),
		p.click("#project-submit"))
	p.waitGone("#form-project")
	p.waitForText("#table-projects tbody", "Dachsanierung")
}

// A role that cannot be changed closes with Done, and any window that nothing
// was typed into closes with a press beside it.
//
// Asked for by the maintainer on 2026-12-01: opening a shipped role to read it
// offered no Done, as the other windows do, and only the role's own way out
// closed it.
func TestAShippedRoleClosesWithDoneOrAPressBesideIt(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()
	p.showView("roles")

	p.run("open a shipped role", p.click(`#table-roles tbody td.actions button`))
	p.waitShown("#form-role")

	if !p.visible("#role-done") || p.visible("#role-reset") || p.visible(`#form-role button[type="submit"]`) {
		t.Error("a shipped role opens without Done, or with a way to save or give up a change nobody can make")
	}

	p.run("done", p.click("#role-done"))
	p.waitGone("#form-role")

	// Beside the window, on the dimmed screen around it.
	p.run("open it again", p.click(`#table-roles tbody td.actions button`))
	p.waitShown("#form-role")
	p.run("press beside it", chromedp.MouseClickXY(8, 400))
	p.waitGone("#form-role")
}

// The second factor's setup and the clock's corrections open in a window of
// their own, and their way out closes it.
//
// Asked for by the maintainer on 2026-12-01, from pictures of both: the setup
// unfolded its code inside the card among the others, and a correction of the
// clock unfolded under the stopwatch's buttons, growing the card as it did.
func TestTheSecondFactorAndTheClocksCorrectionsOpenInAWindow(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	p.showView("settings")
	p.showTabOf("#totp-card")
	p.run("set up a second factor", p.click("#totp-begin"))
	p.waitShown("#totp-qr")

	if where := p.whereFormStands("#totp-card"); !where.InPopup || !where.Modal {
		t.Errorf("the second factor's setup stands %+v, want it in a window over the screen", where)
	}

	p.run("give it up", p.click("#totp-cancel"))
	p.waitShown("#totp-begin")

	if p.whereFormStands("#totp-card").InPopup || p.visible("#totp-qr") {
		t.Error("giving the setup up left its window, or its code, on the screen")
	}

	p.showView("timesheets")
	p.showTabOf("#timer-card")
	p.run("start the clock", p.click("#timer-start"))
	p.waitShown("#timer-adjust-open")
	p.run("correct the start", p.click("#timer-adjust-open"))
	p.waitShown("#form-timer-start")

	if where := p.whereFormStands("#form-timer-start"); !where.InPopup || !where.Modal {
		t.Errorf("correcting the clock's start stands %+v, want it in a window over the screen", where)
	}

	p.run("give it up", p.click("#timer-start-cancel"))
	p.waitGone("#form-timer-start")
}

// A long form keeps its way to save and to give up in sight in its window.
//
// On a telephone the project form is taller than its window and scrolls inside
// it, and its buttons stood under its last field, out of reach until the whole
// form had been scrolled through. They stay at the window's foot now, on the
// window's own glass, until the form is scrolled to where they stand anyway.
func TestALongFormKeepsItsButtonsInSightInItsWindow(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.run("a telephone", chromedp.EmulateViewport(390, 844))
	p.run("open the projects", chromedp.Evaluate(`switchView('projects'); true`, nil))
	p.waitShown("#view-projects")
	p.run("start a new project", p.startCreating("project"))

	var sight struct {
		Scrolls bool    `json:"scrolls"`
		Bottom  float64 `json:"bottom"`
		Window  float64 `json:"window"`
		Ground  string  `json:"ground"`
	}

	p.evalJSON(`JSON.stringify((() => {
		const form = document.querySelector('#form-project');
		form.scrollTop = 0;
		const row = document.querySelector('#project-submit').parentElement;
		return {
			scrolls: form.scrollHeight > form.clientHeight + 1,
			bottom: document.querySelector('#project-submit').getBoundingClientRect().bottom,
			window: form.getBoundingClientRect().bottom,
			ground: getComputedStyle(row).backgroundColor,
		};
	})())`, &sight)

	if !sight.Scrolls {
		t.Fatal("the project form fits its window on a telephone, so this asks nothing")
	}

	if sight.Bottom > sight.Window+1 {
		t.Errorf("with the form at its top, its button ends at %.0fpx and the window at %.0fpx", sight.Bottom, sight.Window)
	}

	if sight.Ground == "rgba(0, 0, 0, 0)" {
		t.Error("the buttons stay in sight on no ground of their own, so the fields scroll through them")
	}
}

// Every window with something to save shows its way to save and to give up
// directly, at every width, and names creating Create and correcting Save.
//
// Asked for by the maintainer on 2026-12-02. The role's window stood its
// buttons under its switches, out of sight on a laptop until every switch had
// been scrolled past, because the buttons stayed at a window's foot only on a
// telephone; and it offered a new role with Save where every other new record
// is made with Create.
func TestAWindowShowsItsWayToSaveAndToGiveUpDirectly(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()
	p.run("a laptop", chromedp.EmulateViewport(1280, 720))

	inSight := func(form, submit, cancel, want string) {
		t.Helper()

		var sight struct {
			Says   string `json:"says"`
			Cancel string `json:"cancel"`
			Submit bool   `json:"submit"`
			GiveUp bool   `json:"giveUp"`
		}

		p.evalJSON(fmt.Sprintf(`JSON.stringify((() => {
			const form = document.querySelector(%q);
			form.scrollTop = 0;
			const frame = form.getBoundingClientRect();
			const seen = (button) => {
				const r = button.getBoundingClientRect();
				return r.width > 0 && r.top >= frame.top - 1 && r.bottom <= frame.bottom + 1;
			};
			const submit = document.querySelector(%q);
			const cancel = document.querySelector(%q);
			return { says: submit.textContent.trim(), cancel: cancel.textContent.trim(), submit: seen(submit), giveUp: seen(cancel) };
		})())`, form, submit, cancel), &sight)

		if sight.Says != want || !sight.Submit || !sight.GiveUp {
			t.Errorf("%s offers %q (in sight: %v) and %q (in sight: %v), want %q and a way to give up, both in sight",
				form, sight.Says, sight.Submit, sight.Cancel, sight.GiveUp, want)
		}
	}

	p.showView("users")
	p.run("start a new user", p.startCreating("user"))
	inSight("#form-user", "#user-submit", "#user-cancel", "Create")
	p.run("give it up", p.click("#user-cancel"))
	p.waitGone("#form-user")

	p.showView("roles")
	p.run("start a new role", p.startCreating("role"))
	inSight("#form-role", `#form-role button[type="submit"]`, "#role-reset", "Create")
	p.run("give it up", p.click("#role-reset"))
	p.waitGone("#form-role")

	var made bool

	p.awaitJSON(`(async () => {
		await api('/roles', { method: 'POST', body: JSON.stringify({
			name: 'reviewer', description: 'Reads their own time', permissions: ['timesheets:read:own'],
		}) });
		await loadRoles();
		return true;
	})()`, &made)

	p.run("correct the role", chromedp.Evaluate(`(() => {
		const row = [...document.querySelectorAll('#table-roles tbody tr')].find((tr) => tr.textContent.includes('reviewer'));
		[...row.querySelectorAll('button')].find((b) => /edit/i.test(b.textContent)).click();
	})()`, nil))
	p.waitShown("#form-role")
	inSight("#form-role", `#form-role button[type="submit"]`, "#role-reset", "Save")
}
