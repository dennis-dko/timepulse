//go:build browser

package browser

import (
	"testing"

	"github.com/chromedp/chromedp"
)

// bookInOneLine opens the time entries' recording and switches its booking card
// to the line, as somebody who books that way does.
func (p *page) bookInOneLine() {
	p.t.Helper()

	p.showTabOf("#form-quick")
	p.run("book in one line", p.click("#booking-mode-line"))
	p.waitShown("#form-quick")
}

// Both ways of booking stand in one card, a switch at its head choosing which:
// the form, or the line. The choice is kept in the browser, and a correction
// still opens its window over the screen whichever the card shows.
//
// Asked for by the maintainer on 2026-12-02: "Booking in one line" and "Book
// time" were two cards one under the other, each the whole width of the screen,
// for one thing done two ways.
func TestBothWaysOfBookingShareOneCard(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	p.run("open the time entries", p.click(`.tab[data-view="timesheets"]`))
	p.showTabOf("#form-timesheet")

	type shown struct {
		Together bool   `json:"together"`
		Form     bool   `json:"form"`
		Line     bool   `json:"line"`
		Pressed  string `json:"pressed"`
	}

	read := func() shown {
		var got shown

		p.evalJSON(`JSON.stringify((() => {
			const card = document.querySelector('#booking-card');
			const seen = (selector) => document.querySelector(selector)?.getBoundingClientRect().height > 0;
			return {
				together: Boolean(card) && card.contains(document.querySelector('#form-quick'))
					&& card.contains(document.querySelector('#form-timesheet')),
				form: seen('#form-timesheet'),
				line: seen('#form-quick'),
				pressed: [...document.querySelectorAll('#booking-modes [aria-pressed="true"]')].map((b) => b.id).join(','),
			};
		})())`, &got)

		return got
	}

	if got := read(); !got.Together || !got.Form || got.Line || got.Pressed != "booking-mode-form" {
		t.Fatalf("the recording tab shows %+v, want both ways in one card, the form shown and pressed", got)
	}

	p.run("book in one line", p.click("#booking-mode-line"))

	if got := read(); got.Form || !got.Line || got.Pressed != "booking-mode-line" {
		t.Errorf("after choosing the line the card shows %+v, want the line alone, pressed", got)
	}

	p.run("come back", chromedp.Reload())
	p.settled()
	p.run("open the time entries again", chromedp.Evaluate(`switchView('timesheets')`, nil))
	p.showTabOf("#form-timesheet")
	p.waitShown("#booking-card")

	if got := read(); got.Form || !got.Line {
		t.Errorf("after a reload the card shows %+v, want the line it was left on", got)
	}

	// A correction opens the form over the screen even while the card shows
	// the line, and the card shows the line again once it is closed.
	if status := p.askThePage("POST", "/timesheets",
		`JSON.stringify({ date: todayISO(), durationHours: 2 })`); status != "201" {
		t.Fatalf("booking an entry answered %s", status)
	}

	p.run("list the entries", chromedp.Evaluate(`refreshAll()`, nil))
	p.showTabOf("#entries-card")
	p.waitForNode("#table-timesheets tbody tr")
	p.run("correct the entry", p.click(`#table-timesheets tbody tr td.actions button.link:first-child`))
	p.waitShown("#form-timesheet")

	if where := p.whereFormStands("#form-timesheet"); !where.InPopup {
		t.Fatalf("the correction stands %+v, want it in its window", where)
	}

	p.run("give it up", p.click("#timesheet-cancel"))
	p.waitFor("the correction to close", func() bool { return !p.whereFormStands("#form-timesheet").InPopup })
	p.showTabOf("#form-timesheet")

	if got := read(); got.Form || !got.Line {
		t.Errorf("after the correction the card shows %+v, want the line it was left on", got)
	}
}

// A line can be kept as a template, as the form's fields can: its project, its
// hours and its words, without the day. A line naming a project there is no
// knowing keeps nothing and says why.
//
// Asked for by the maintainer on 2026-12-02.
func TestALineCanBeKeptAsATemplate(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	var project int

	p.awaitJSON(`(async () => {
		const made = await api('/projects', { method: 'POST', body: JSON.stringify({
			name: 'Website relaunch', startDate: todayISO().slice(0, 4) + '-01-01' }) });
		await loadProjects();
		return made.id;
	})()`, &project)

	const line = `#form-quick input[name="line"]`

	p.run("open the time entries", p.click(`.tab[data-view="timesheets"]`))
	p.bookInOneLine()

	p.run("write a line nobody can read a project from", chromedp.SendKeys(line, "1h @nowhere", chromedp.ByQuery))
	p.run("keep it as a template", p.click("#quick-template-save"))
	p.waitForText("#quick-preview", "nowhere")

	// Read once nothing is on its way, so a save that was sent has landed.
	p.atRest()

	var none int

	p.awaitJSON(`api('/me/templates').then((answer) => answer.items.length)`, &none)

	if none != 0 {
		t.Fatalf("a line naming no project there is kept %d templates", none)
	}

	p.run("write a line", chromedp.Evaluate(`document.querySelector('#form-quick input[name="line"]').value = ''`, nil),
		chromedp.SendKeys(line, "2,5h Website relaunch #meeting Kundentermin", chromedp.ByQuery))
	p.run("keep it as a template", p.click("#quick-template-save"))

	var kept []struct {
		Project     int     `json:"projectId"`
		Hours       float64 `json:"durationHours"`
		Description string  `json:"description"`
	}

	p.waitFor("the template to be kept", func() bool {
		p.awaitJSON(`api('/me/templates').then((answer) => answer.items)`, &kept)

		return len(kept) > 0
	})

	if len(kept) != 1 || kept[0].Project != project || kept[0].Hours != 2.5 || kept[0].Description != "#meeting Kundentermin" {
		t.Errorf("the line was kept as %+v, want one template for project %d, 2.5 hours, \"#meeting Kundentermin\"",
			kept, project)
	}
}
