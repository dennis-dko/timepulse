//go:build browser

package browser

import (
	"fmt"
	"testing"

	"github.com/chromedp/chromedp"
)

// A correction saved after somebody else changed the entry asks before writing
// over it. Declined, nothing is written and the form keeps what was typed;
// confirmed, what the form holds is saved over the other change.
//
// The second save used to be written over the first without a word to either
// of them: two devices, or an owner and the manager looking after them, each
// believing their correction had stood.
func TestACorrectionOfAnEntryChangedMeanwhileAsksFirst(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	if status := p.askThePage("POST", "/timesheets",
		`JSON.stringify({ date: '2026-08-03', durationHours: 2, description: 'Planning' })`); status != "201" {
		t.Fatalf("booking answered %s", status)
	}

	p.run("open the entries", p.click(`.tab[data-view="timesheets"]`),
		p.click(`#timesheets-tabs [data-card-tab="entries"]`),
		chromedp.Evaluate(`loadTimesheets()`, nil))
	p.waitForText("#table-timesheets tbody", "Planning")
	p.run("correct the entry", p.click(`#table-timesheets tbody tr:first-child .actions button.link:not(.danger)`))

	id := p.value(`#form-timesheet input[name="id"]`)
	if id == "" || p.value(`#form-timesheet input[name="version"]`) == "" {
		t.Fatalf("the correction opened with id %q and version %q", id, p.value(`#form-timesheet input[name="version"]`))
	}

	// Another device corrects it while the form is open.
	if status := p.askThePage("PUT", "/timesheets/"+id, `JSON.stringify({ durationHours: 5 })`); status != "200" {
		t.Fatalf("the other correction answered %s", status)
	}

	p.run("type and save", chromedp.Evaluate(`document.querySelector('#form-timesheet').elements.description.value = 'Mine'; true`, nil),
		p.click(`#timesheet-submit`))
	p.waitForText(".confirm-card h2", "Changed in the meantime")

	p.run("keep theirs", p.click(".confirm-card button.secondary"))

	if stored := p.entryAsStored(id); stored != "5|Planning" {
		t.Errorf("declining wrote the entry: it holds %q, want the other change's 5|Planning", stored)
	}

	if typed := p.value(`#form-timesheet input[name="description"]`); typed != "Mine" {
		t.Errorf("declining left %q in the form, want what was typed", typed)
	}

	p.run("save again, and mine over theirs", p.click(`#timesheet-submit`))
	p.waitForText(".confirm-card h2", "Changed in the meantime")
	p.run("save mine", p.click(".confirm-card button.confirm-proceed"))
	p.waitForText("#table-timesheets tbody", "Mine")

	if stored := p.entryAsStored(id); stored != "2|Mine" {
		t.Errorf("saving mine left the entry holding %q, want the form's 2|Mine", stored)
	}
}

// entryAsStored is an entry's hours and description as the server holds them.
func (p *page) entryAsStored(id string) string {
	p.t.Helper()

	var stored string

	p.run("read entry "+id, chromedp.Evaluate(fmt.Sprintf(`(async () => {
		const r = await fetch('/api/v1/timesheets/%s', { credentials: 'same-origin' });
		const entry = (await r.json()).data;
		return entry.durationHours + '|' + (entry.description ?? '');
	})()`, id), &stored, awaitPromise))

	return stored
}

// A settings card saved after another administrator saved it asks before
// writing over their values, and saving it anyway stores what the card holds.
func TestASettingsCardChangedMeanwhileAsksFirst(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()

	p.run("open Settings", p.openFromTheAccount("admin"))
	p.showTabOf("#form-operational")
	p.atRest()

	if p.value(`#form-operational input[name="version"]`) == "" {
		t.Fatal("the limits card was filled without a version")
	}

	// Typed rather than set, so the card counts as being filled in and nothing
	// refills it under the reader when the other save is announced.
	p.run("start changing a limit",
		chromedp.Evaluate(`document.querySelector('#form-operational').elements.sessionLifetimeHours.value = ''; true`, nil),
		chromedp.SendKeys(`#form-operational input[name="sessionLifetimeHours"]`, "6", chromedp.ByQuery))

	if status := p.askThePage("PUT", "/settings/operational", `JSON.stringify({ maxDailyHours: 11 })`); status != "200" {
		t.Fatalf("the other administrator's save answered %s", status)
	}

	p.run("save", p.click(`#form-operational button[type="submit"]`))
	p.waitForText(".confirm-card h2", "Changed in the meantime")
	p.run("save mine", p.click(".confirm-card button.confirm-proceed"))
	p.atRest()

	var configured map[string]any

	p.awaitJSON(`api('/settings/operational').then((s) => s.configured ?? {})`, &configured)

	if configured["sessionLifetimeHours"] != float64(6) {
		t.Errorf("saving mine stored %v, want the session lifetime of 6 the card held", configured)
	}

	if hours, kept := configured["maxDailyHours"]; kept && hours != nil {
		t.Errorf("saving mine kept the other administrator's %v hours a day the card did not hold", hours)
	}
}
