//go:build browser

package browser

import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// Clicking a time entry in the calendar has to open it for correcting.
//
// The calendar could be read but not acted on: the day opened a table of
// entries, and there it stopped. Worse, the interface had no way to change an
// entry at all - the API has taken a full update from the beginning, but the only
// route the screen offered was deleting the entry and typing it again. So this
// covers both halves: the row opens the entry - over the calendar, since
// 2026-12-01, rather than on the time entries' screen - and saving it corrects
// that entry instead of booking a second one.
func TestACalendarEntryOpensForEditing(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	// On today, so it lands in the month the calendar opens on - the date field
	// already points there.
	p.run("book an entry",
		chromedp.Click(`.tab[data-view="timesheets"]`, chromedp.ByQuery),
		chromedp.WaitVisible("#form-timesheet", chromedp.ByID),
		chromedp.SetValue(`#form-timesheet input[name="durationHours"]`, "3.5", chromedp.ByQuery),
		chromedp.SendKeys(`#form-timesheet input[name="description"]`,
			"Typed with a slip", chromedp.ByQuery),
		p.click(`#form-timesheet button[type="submit"]`),
	)

	p.run("open today in the calendar",
		chromedp.Click(`.tab[data-view="calendar"]`, chromedp.ByQuery),
		chromedp.WaitVisible(".cal-day.has-entries", chromedp.ByQuery),
		p.click(".cal-day.has-entries"),
		chromedp.WaitVisible("#table-calendar-day tbody tr.clickable", chromedp.ByQuery),
	)

	// A cell rather than the row, so the click cannot land on one of the action
	// buttons the row also carries.
	p.run("click the entry", p.click("#table-calendar-day tbody tr.clickable td"))

	p.waitShown("#form-timesheet")

	if where := p.whereFormStands("#form-timesheet"); !where.InPopup || !p.visible("#view-calendar") {
		t.Fatalf("clicking an entry should bring up the form that edits it over the calendar, and it stands %+v"+
			"\n\napplication log:\n%s", where, p.app.Log())
	}

	if id := p.value(`#form-timesheet input[name="id"]`); id == "" {
		t.Error("the form is not pointed at the entry that was clicked")
	}

	if got := p.value(`#form-timesheet input[name="durationHours"]`); got != "3.5" {
		t.Errorf("the form holds %q hours, want the entry's 3.5", got)
	}

	if got := p.value(`#form-timesheet input[name="description"]`); got != "Typed with a slip" {
		t.Errorf("the form holds the description %q, want the entry's", got)
	}

	// Saving the correction has to change that entry, not add another one.
	p.run("correct the hours",
		chromedp.SetValue(`#form-timesheet input[name="durationHours"]`, "4.25", chromedp.ByQuery),
		p.click(`#form-timesheet button[type="submit"]`),
	)

	deadline := time.Now().Add(waitPatience)
	for time.Now().Before(deadline) {
		if strings.Contains(p.text("#table-timesheets tbody"), "4.25") {
			break
		}

		time.Sleep(300 * time.Millisecond)
	}

	var rows int

	p.run("count the entries", chromedp.Evaluate(
		`document.querySelectorAll('#table-timesheets tbody tr').length`, &rows))

	if rows != 1 {
		t.Errorf("there are %d entries after correcting one; the save booked a second entry",
			rows)
	}

	if body := p.text("#table-timesheets tbody"); !strings.Contains(body, "4.25") {
		t.Errorf("the corrected hours never reached the table\n\ntable:\n%s\n\napplication log:\n%s",
			body, p.app.Log())
	}

	// And the form goes back to booking, or the next entry typed would silently
	// overwrite the one just corrected.
	if id := p.value(`#form-timesheet input[name="id"]`); id != "" {
		t.Errorf("the form is still pointed at entry %s after saving", id)
	}

	// Back to booking is back to its place as well. The save puts the form
	// there before the views reload, so by the time the table shows the
	// correction the window is gone, or it was never closed.
	if p.whereFormStands("#form-timesheet").InPopup {
		t.Error("the correction's window still stands over the calendar after saving")
	}
}

// A day chosen in the calendar opens in a window over the month, and stays
// open, showing what it holds now, while one of its entries is corrected.
//
// Asked for by the maintainer on 2026-12-02: the day's entries opened in a card
// under the month, below the fold on most screens, where pressing a day seemed
// to do nothing. Escape closes the window on top and only that one - with the
// correction open over the day, every window listening for the key closed at
// once.
func TestAChosenDayOpensInAWindow(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	p.run("book an entry",
		chromedp.Click(`.tab[data-view="timesheets"]`, chromedp.ByQuery),
		chromedp.WaitVisible("#form-timesheet", chromedp.ByID),
		chromedp.SetValue(`#form-timesheet input[name="durationHours"]`, "3.5", chromedp.ByQuery),
		p.click(`#form-timesheet button[type="submit"]`),
	)

	p.run("open today in the calendar",
		chromedp.Click(`.tab[data-view="calendar"]`, chromedp.ByQuery),
		chromedp.WaitVisible(".cal-day.has-entries", chromedp.ByQuery),
		p.click(".cal-day.has-entries"),
		chromedp.WaitVisible("#table-calendar-day tbody tr.clickable", chromedp.ByQuery),
	)

	if where := p.whereFormStands("#calendar-day-card"); !where.InPopup || !where.Covers || !where.Modal {
		t.Fatalf("the chosen day stands %+v, want it in a window over the month", where)
	}

	// The correction opens over the day, and Escape gives up the correction alone.
	p.run("open the entry", p.click("#table-calendar-day tbody tr.clickable td"))
	p.waitShown("#form-timesheet")
	p.run("give the correction up", chromedp.KeyEvent(kb.Escape))
	p.waitFor("the correction to close", func() bool { return !p.whereFormStands("#form-timesheet").InPopup })

	if where := p.whereFormStands("#calendar-day-card"); !where.InPopup || !p.visible("#calendar-day-card") {
		t.Fatalf("Escape on the correction closed the day under it as well: the day stands %+v", where)
	}

	// Corrected, the day shows the entry as it is now.
	p.run("open the entry again", p.click("#table-calendar-day tbody tr.clickable td"))
	p.waitShown("#form-timesheet")
	p.run("correct the hours",
		chromedp.SetValue(`#form-timesheet input[name="durationHours"]`, "4.25", chromedp.ByQuery),
		p.click(`#form-timesheet button[type="submit"]`),
	)
	p.waitForText("#table-calendar-day tbody", "4.25")

	if !p.whereFormStands("#calendar-day-card").InPopup {
		t.Error("the day's window closed when one of its entries was corrected")
	}

	p.run("close the day", chromedp.KeyEvent(kb.Escape))
	p.waitFor("the day's window to close", func() bool { return !p.whereFormStands("#calendar-day-card").InPopup })

	if p.visible("#calendar-day-card") || p.count(".form-overlay") != 0 {
		t.Errorf("after closing, the day is shown: %v, and %d windows stand over the screen",
			p.visible("#calendar-day-card"), p.count(".form-overlay"))
	}
}

// A key pressed on one of a day's row buttons is the button's: Enter on the
// row's ⋯ opens its menu, and Enter on delete there asks whether to delete the
// entry - neither opens it for correcting.
//
// The row answers Enter and Space itself, because a row is not a control the
// browser would give a keyboard to - and it answered them from inside its own
// buttons as well. Cancelling the key cancelled the button's press, so from the
// keyboard every action in a day's row opened the entry instead.
//
// The day stands in a window, and Escape in the row's menu closes the menu and
// nothing else: the window under it stays open.
func TestADayRowsButtonsAnswerTheirOwnKeys(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	p.run("book an entry",
		chromedp.Click(`.tab[data-view="timesheets"]`, chromedp.ByQuery),
		chromedp.WaitVisible("#form-timesheet", chromedp.ByID),
		chromedp.SetValue(`#form-timesheet input[name="durationHours"]`, "2", chromedp.ByQuery),
		p.click(`#form-timesheet button[type="submit"]`),
	)

	p.run("open today in the calendar",
		chromedp.Click(`.tab[data-view="calendar"]`, chromedp.ByQuery),
		chromedp.WaitVisible(".cal-day.has-entries", chromedp.ByQuery),
		p.click(".cal-day.has-entries"),
		chromedp.WaitVisible("#table-calendar-day tbody tr.clickable", chromedp.ByQuery),
	)

	const more = "#table-calendar-day tbody tr.clickable .row-more"
	const menu = "#table-calendar-day tbody tr.clickable .row-menu"

	p.run("open the row's menu from the keyboard",
		chromedp.Focus(more, chromedp.ByQuery),
		chromedp.KeyEvent(kb.Enter),
	)
	p.waitShown(menu)

	p.run("leave the menu", chromedp.KeyEvent(kb.Escape))
	p.waitGone(menu)

	if !p.visible("#calendar-day-card") {
		t.Fatal("Escape in the row's menu closed the day's window as well")
	}

	p.run("choose delete in the menu",
		chromedp.KeyEvent(kb.Enter),
		chromedp.KeyEvent(kb.End),
		chromedp.KeyEvent(kb.Enter),
	)

	p.waitShown(".confirm-actions")

	if p.visible("#form-timesheet") {
		t.Error("Enter on the delete opened the entry for correcting as well")
	}

	// And on the row itself the key is still the row's.
	p.run("keep the entry", p.click(`.confirm-actions button.secondary`))
	p.waitGone(".confirm-actions")
	p.run("press Enter on the row",
		chromedp.Focus("#table-calendar-day tbody tr.clickable", chromedp.ByQuery),
		chromedp.KeyEvent(kb.Enter),
	)

	p.waitShown("#form-timesheet")
}
