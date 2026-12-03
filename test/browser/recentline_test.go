//go:build browser

package browser

import (
	"testing"

	"github.com/chromedp/chromedp"
)

// TestEachOfTheLastEntriesStandsOnOneLine holds the greeting's last entries to a
// line each, the description cut short with the whole of it in its tooltip.
//
// A description too long to stand beside its project went onto a second line,
// the tile grew with it, and every tile of its row with the tile - the
// maintainer's dashboard on a window 1,256 pixels high came out a few pixels
// taller than the window and scrolled although nothing on it was hidden, which
// he asked about on 2026-12-03.
func TestEachOfTheLastEntriesStandsOnOneLine(t *testing.T) {
	t.Parallel()

	const long = "Release planning with the whole team, the customer and the people who run the shop"

	p := open(t)
	p.run("a laptop", chromedp.EmulateViewport(1280, 900))
	p.readyWorker()

	var booked bool

	p.awaitJSON(`(async () => {
		const today = new Date().toISOString().slice(0, 10);
		const made = await api('/projects', { method: 'POST', body: JSON.stringify({ name: 'Website', startDate: today }) });
		for (const words of ['Stand-up', '`+long+`']) {
			await api('/timesheets', { method: 'POST', body: JSON.stringify({
				projectId: made.id, date: today, durationHours: 1, description: words }) });
		}
		await refreshAll();
		return true;
	})()`, &booked)

	p.run("open the greeting", chromedp.Evaluate(`switchView('welcome')`, nil))
	p.waitForText("#welcome-recent-list", "Stand-up")

	var rows []struct {
		Height float64 `json:"height"`
		Note   string  `json:"note"`
		Title  string  `json:"title"`
	}

	p.evalJSON(`JSON.stringify([...document.querySelectorAll('#welcome-recent-list .welcome-recent-row')].map((row) => {
		const note = row.querySelector('.welcome-recent-note');
		return { height: row.getBoundingClientRect().height, note: note?.textContent ?? '', title: note?.title ?? '' };
	}))`, &rows)

	if len(rows) != 2 {
		t.Fatalf("the greeting lists %d entries, want the two booked", len(rows))
	}

	short, cut := rows[0], rows[1]
	if short.Note != "Stand-up" {
		short, cut = rows[1], rows[0]
	}

	if cut.Height > short.Height+1 {
		t.Errorf("the entry with a long description stands %.0f pixels high and the one with a short one %.0f: "+
			"the long one went onto a second line", cut.Height, short.Height)
	}

	if cut.Title != long {
		t.Errorf("the cut description's tooltip says %q, want the whole of it", cut.Title)
	}
}
