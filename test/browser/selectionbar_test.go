//go:build browser

package browser

import (
	"fmt"
	"math"
	"testing"

	"github.com/chromedp/chromedp"
)

// Ticking a row leaves the table where it was. The bar that acts on ticked rows
// stood above the table and came in the moment the first row was ticked, so the
// table and the row under the pointer moved down by the bar's height - the
// maintainer asked on 2026-12-06 for that jolt to go, and chose the bar that
// floats at the foot of the table the next day.
func TestTickingARowLeavesTheTableWhereItWas(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.showView("projects")

	var made int

	p.awaitJSON(`(async () => {
		for (const name of ['Customer portal', 'Internal tools', 'Website']) {
			await api('/projects', { method: 'POST', body: JSON.stringify({ name, startDate: '2026-01-01' }) });
		}
		await loadProjects();
		return document.querySelectorAll('#table-projects tbody input.row-pick').length;
	})()`, &made)

	if made != 3 {
		t.Fatalf("the projects table offers %d rows to tick, want 3", made)
	}

	const box = `#table-projects tbody tr:nth-child(2) input.row-pick`

	where := func() (table, row float64) {
		var at []float64

		p.evalJSON(`JSON.stringify([
			document.querySelector('#table-projects').getBoundingClientRect().top,
			document.querySelector('`+box+`').getBoundingClientRect().top,
		])`, &at)

		return at[0], at[1]
	}

	tableBefore, rowBefore := where()

	p.run("tick a row", p.click(box))
	p.waitShown(`.card:has(#table-projects) .bulk-bar.shown`)

	tableAfter, rowAfter := where()

	if moved := tableAfter - tableBefore; math.Abs(moved) > 0.5 {
		t.Errorf("ticking a row moved the table %.0fpx", moved)
	}

	if moved := rowAfter - rowBefore; math.Abs(moved) > 0.5 {
		t.Errorf("ticking a row moved the box just ticked %.0fpx away from the pointer", moved)
	}
}

// The bar stays in view while the rows it counts are. Above the table it was out
// of sight as soon as the table's top was scrolled away; at the foot of the table
// it floats at the foot of the window while the card reaches past it. It stands
// in for the page steps while rows are ticked - turning the page drops what is
// ticked, so they have nothing to offer a selection - and its own way out unticks
// every row and gives the steps back.
func TestTheSelectionBarStaysInViewAtTheFootOfTheWindow(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.run("a laptop", chromedp.EmulateViewport(1280, 720))
	p.showView("projects")

	const (
		card = `.card:has(#table-projects)`
		bar  = card + ` .bulk-bar.shown`
		nav  = card + ` .pager`
	)

	fillWithProjects(p, 30)
	p.waitShown(nav)

	placeTable, barPosition := tableAndBarPlacing(p, card)

	// The table's top scrolled out of the window, and a row still in it ticked.
	placeTable(-30)
	p.run("tick a row in view", chromedp.Evaluate(
		`document.querySelector('#table-projects tbody tr:nth-child(4) input.row-pick').click()`, nil))
	p.waitShown(bar)

	if top, bottom, height := barPosition(); top < 0 || bottom > height {
		t.Errorf("with the table's top scrolled away the bar stands from %.0f to %.0f, outside a window %.0f high",
			top, bottom, height)
	}

	// The card's end below the window: the bar floats at the window's foot.
	placeTable(400)

	if _, bottom, height := barPosition(); height-bottom < 0 || height-bottom > 40 {
		t.Errorf("with the card reaching past the window the bar ends %.0fpx above its foot, want it floating there",
			height-bottom)
	}

	if p.visible(nav) {
		t.Error("the page steps are still shown while rows are ticked")
	}

	p.run("leave the selection", p.click(bar+` .bulk-clear`))
	p.waitGone(bar)

	if got := p.count(`#table-projects tbody input.row-pick:checked`); got != 0 {
		t.Errorf("%d rows are still ticked after the bar's way out", got)
	}

	if !p.visible(nav) {
		t.Error("the page steps did not come back once nothing was ticked")
	}

	var focused bool

	p.evalJSON(`JSON.stringify(document.activeElement?.matches('#table-projects thead .pick-all') ?? false)`, &focused)

	if !focused {
		t.Error("after the bar's way out the focus is not on the box that ticks every row")
	}
}

// On a telephone the bar floats above the dock rather than behind it: the dock
// stands at the foot of the screen, where the bar would otherwise float.
func TestTheSelectionBarFloatsAboveTheDock(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.run("a telephone", chromedp.EmulateViewport(390, 844, chromedp.EmulateMobile, chromedp.EmulateTouch))

	// The projects stand behind More on a telephone, not in the dock.
	p.run("open More", p.click("#nav-toggle"))
	p.run("open the projects", p.click(`.tab[data-view="projects"]`))
	p.waitShown("#view-projects")

	const card = `.card:has(#table-projects)`

	fillWithProjects(p, 30)
	p.waitShown(card + ` .pager`)

	placeTable, barPosition := tableAndBarPlacing(p, card)

	placeTable(300)
	p.run("tick a row in view", chromedp.Evaluate(
		`document.querySelector('#table-projects tbody tr:nth-child(2) input.row-pick').click()`, nil))
	p.waitShown(card + ` .bulk-bar.shown`)

	_, bottom, _ := barPosition()

	var dock float64

	p.evalJSON(`JSON.stringify(document.querySelector('#dock').getBoundingClientRect().top)`, &dock)

	if bottom > dock-4 {
		t.Errorf("the bar ends at %.0f and the dock begins at %.0f, so the dock covers the bar", bottom, dock)
	}
}

// fillWithProjects gives the signed-in account n projects, numbered so their
// order is known, and draws the table again.
func fillWithProjects(p *page, n int) {
	p.t.Helper()

	var made int

	p.awaitJSON(fmt.Sprintf(`(async () => {
		for (let i = 1; i <= %d; i++) {
			const name = 'Project ' + String(i).padStart(2, '0');
			await api('/projects', { method: 'POST', body: JSON.stringify({ name, startDate: '2026-01-01' }) });
		}
		await loadProjects();
		return document.querySelectorAll('#table-projects tbody tr').length;
	})()`, n), &made)

	if made == 0 {
		p.t.Fatal("the projects table drew no rows")
	}
}

// tableAndBarPlacing answers two helpers for a card's table: one scrolls the
// window until the top of the table's box stands y pixels from the window's top,
// and one answers where the card's selection bar stands and how high the window
// is. The page is given room to scroll first, so that the place asked for can
// be reached whatever else the screen holds.
func tableAndBarPlacing(p *page, card string) (func(y int), func() (top, bottom, height float64)) {
	p.t.Helper()

	p.run("give the page room to scroll", chromedp.Evaluate(`document.body.style.paddingBottom = '2000px'`, nil))

	place := func(y int) {
		p.run(fmt.Sprintf("put the table's top at %d", y), chromedp.Evaluate(fmt.Sprintf(`(() => {
			const box = document.querySelector('%s #table-projects').parentElement;
			window.scrollBy(0, box.getBoundingClientRect().top - %d);
		})()`, card, y), nil))
	}

	// Measured once the bar has finished coming in, which it does from a little
	// lower down.
	where := func() (top, bottom, height float64) {
		var at []float64

		p.awaitJSON(fmt.Sprintf(`(async () => {
			const bar = document.querySelector('%s .bulk-bar.shown');
			await Promise.all(bar.getAnimations().map((a) => a.finished));
			const box = bar.getBoundingClientRect();
			return [box.top, box.bottom, window.innerHeight];
		})()`, card), &at)

		return at[0], at[1], at[2]
	}

	return place, where
}
