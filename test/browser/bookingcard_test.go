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
