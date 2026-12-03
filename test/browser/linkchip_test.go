//go:build browser

package browser

import (
	"strconv"
	"testing"

	"github.com/chromedp/chromedp"
)

// TestALinkStandsOutOnceItIsShown holds the links that act - "Customize
// dashboard", and the way from a tile to its screen - to what the maintainer
// asked for on 2026-12-02: that they stand out more. They were coloured words on
// the card. "Customize dashboard" still comes up only under the pointer, as he
// asked the same day, and stands out once it does.
func TestALinkStandsOutOnceItIsShown(t *testing.T) {
	t.Parallel()

	p := openWithBrowser(t, []chromedp.ExecAllocatorOption{aMouse})
	p.readyWorker()

	p.run("open the greeting", chromedp.Evaluate(`switchView('welcome')`, nil))
	p.waitShown("#glance-balance")

	p.pointAt("#site-footer")
	p.waitForOpacity("#dashboard-edit", "0")

	p.pointAt("#dashboard")
	p.waitForOpacity("#dashboard-edit", "1")

	for _, link := range []string{"#dashboard-edit", "#welcome-week-open"} {
		var look struct {
			Background string `json:"background"`
			Weight     string `json:"weight"`
		}

		p.evalJSON(`JSON.stringify((() => {
			const style = getComputedStyle(document.querySelector('`+link+`'));
			return { background: style.backgroundColor, weight: style.fontWeight };
		})())`, &look)

		if look.Background == "rgba(0, 0, 0, 0)" {
			t.Errorf("%s is drawn as bare words on the card, with nothing behind them", link)
		}

		if weight, _ := strconv.Atoi(look.Weight); weight < 600 {
			t.Errorf("%s is set in weight %s, lighter than the labels around it", link, look.Weight)
		}
	}
}

// TestTwoLinksInARowStandApart holds a row's actions to standing apart where a
// reader sees them: a chip's edge where it has a ground, its words where it has
// none. Drawn as chips, "edit", "complete" and "delete" stood edge to edge in
// every table, which the pictures retaken for the README showed on 2026-12-03
// and no case had measured - the button-space check leaves a table's buttons
// out. They are words again in a row, which is what keeps the accounts table
// inside its card.
func TestTwoLinksInARowStandApart(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.run("a laptop", chromedp.EmulateViewport(1280, 900))
	p.readyWorker()

	var made bool

	p.awaitJSON(`(async () => {
		const today = new Date().toISOString().slice(0, 10);
		await api('/projects', { method: 'POST', body: JSON.stringify({ name: 'Website relaunch', startDate: today }) });
		await refreshAll();
		return true;
	})()`, &made)

	p.run("open the projects", chromedp.Evaluate(`switchView('projects')`, nil))
	p.waitForText("#table-projects tbody", "Website relaunch")

	var gaps []float64

	p.evalJSON(`JSON.stringify((() => {
		// What is seen of a link: its chip where it has a ground, its words where not.
		const seen = (link) => {
			if (getComputedStyle(link).backgroundColor !== 'rgba(0, 0, 0, 0)') return link.getBoundingClientRect();
			const range = document.createRange();
			range.selectNodeContents(link);
			return range.getBoundingClientRect();
		};
		const actions = document.querySelector('#table-projects tbody td.actions');
		const links = [...actions.querySelectorAll(':scope > button.link')];
		const out = [];
		for (let i = 1; i < links.length; i++) {
			const before = seen(links[i - 1]);
			const after = seen(links[i]);
			if (Math.abs(before.top - after.top) < 4) out.push(after.left - before.right);
		}
		return out;
	})())`, &gaps)

	if len(gaps) == 0 {
		t.Fatal("the row has no two actions side by side to measure")
	}

	for _, gap := range gaps {
		if gap < 4 {
			t.Errorf("two actions of a row stand %.1f pixels apart where a reader sees them, want room between", gap)
		}
	}
}
