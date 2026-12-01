//go:build browser

package browser

import (
	"testing"

	"github.com/chromedp/chromedp"
)

// A correction opened from the list of entries opens over it, and leaves it
// where it was.
//
// The list stands on a tab of its own, and the form that corrects an entry
// stands on the recording tab, where it books one. "Edit" in the list used to
// switch to the form's tab and back again once the correction was saved or
// given up; since 2026-12-01 the correction opens over the list, and either way
// out leaves the list on screen rather than somebody on a form with nothing
// more to do there.
func TestACorrectionOpenedFromTheListLeavesTheListWhereItWas(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	var booked bool

	p.awaitJSON(`(async () => {
		for (const description of ['first', 'second']) {
			await api('/timesheets', { method: 'POST', body: JSON.stringify({ date: todayISO(), durationHours: 1.5, description }) });
		}
		return true;
	})()`, &booked)

	showTimeView(p)
	p.waitForText("#table-timesheets tbody", "second")

	for _, leave := range []struct{ how, button string }{
		{"saved", "#timesheet-submit"},
		{"given up", "#timesheet-cancel"},
	} {
		p.run("correct an entry from the list",
			p.click(`#table-timesheets tbody tr:first-child .actions button.link`),
			chromedp.WaitVisible("#timesheet-cancel", chromedp.ByID))

		if !p.whereFormStands("#form-timesheet").InPopup || !p.visible("#entries-card") {
			t.Fatal("the form that corrects an entry did not open over the list it was opened from")
		}

		p.run("leave the correction "+leave.how, p.click(leave.button))

		// The window closes once the server has answered the save, and the list
		// stood under it the whole time, so waiting for the list would wait for
		// nothing - and asked too early, the form is still on screen.
		p.waitGone("#form-timesheet")

		if !p.visible("#entries-card") {
			t.Errorf("a correction %s leaves somebody somewhere other than the list it came from", leave.how)
		}
	}
}
