//go:build browser

package browser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// The year is drawn a tile a day: today as dark as its six hours make it, the
// state's public holidays and the days away outlined, and the same year month by
// month as figures beside the year before.
func TestTheYearIsDrawnATileADay(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	var daysInYear int

	p.awaitJSON(`(async () => {
		const year = Number(todayISO().slice(0, 4));
		await api('/me/holidays', { method: 'PUT', body: JSON.stringify({ place: 'DE-BY' }) });
		await api('/timesheets', { method: 'POST', body: JSON.stringify({ date: todayISO(), durationHours: 6 }) });
		const monday = new Date(Date.UTC(year, 2, 1));
		while (monday.getUTCDay() !== 1) monday.setUTCDate(monday.getUTCDate() + 1);
		const day = monday.toISOString().slice(0, 10);
		await api('/me/absences', { method: 'POST', body: JSON.stringify({ from: day, to: day, kind: 'sick' }) });
		return (year % 4 === 0 && year % 100 !== 0) || year % 400 === 0 ? 366 : 365;
	})()`, &daysInYear)

	p.run("open the evaluations", p.click(`.tab[data-view="overtime"]`),
		p.click(`#overtime-tabs [data-card-tab="year"]`),
		chromedp.WaitVisible("#year-card", chromedp.ByID))

	p.waitFor("a tile for every day of the year", func() bool {
		return p.count("#year-tiles .year-tile:not(.outside)") == daysInYear
	})

	if p.count("#year-tiles .year-tile.today.level-3") != 1 {
		t.Error("today's six hours are not drawn at the third step")
	}

	if p.count("#year-tiles .year-tile.holiday") < 9 {
		t.Errorf("%d holidays are outlined, want at least the nine every state keeps",
			p.count("#year-tiles .year-tile.holiday"))
	}

	if p.count("#year-tiles .year-tile.away") != 1 {
		t.Errorf("%d days are outlined as away, want the one sick day", p.count("#year-tiles .year-tile.away"))
	}

	p.waitForRows("#table-year tbody tr", 12)

	if summary := p.text("#year-summary"); !strings.Contains(summary, "Booked:") || !strings.Contains(summary, "to the same day") {
		t.Errorf("the year is summed up as %q, want what was booked and the year before to the same day", summary)
	}
}

// The year fits a tablet's window, and scrolls only on a telephone.
//
// A tile was twelve pixels at every width, so the year's fifty-three weeks came
// to 742 pixels and an iPad held upright gives the card 690 - the last weeks of
// December lay past its edge on a screen with no scroll bar to say so. A
// telephone scrolls the year sideways, as the card says it should rather than
// squeeze it; from a tablet's width on the whole year is in view. Asked at 768
// with a desktop's scroll bar as well as a tablet's overlay one.
func TestTheYearFitsATablet(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	p.run("open the overtime", p.click(`.tab[data-view="overtime"]`),
		p.click(`#overtime-tabs [data-card-tab="year"]`),
		chromedp.WaitVisible("#year-card", chromedp.ByID))
	p.waitForNode("#year-tiles .year-tile")

	for _, size := range []struct {
		w, h   int64
		mobile bool
	}{{768, 1024, true}, {768, 1024, false}, {820, 1180, true}, {1024, 768, true}} {
		opts := []chromedp.EmulateViewportOption{}
		if size.mobile {
			opts = append(opts, chromedp.EmulateMobile, chromedp.EmulateTouch)
		}

		p.run(fmt.Sprintf("%dx%d", size.w, size.h), chromedp.EmulateViewport(size.w, size.h, opts...))

		var fit struct {
			Wide float64 `json:"wide"`
			Room float64 `json:"room"`
		}

		p.evalJSON(`(() => {
			const wrap = document.querySelector('#year-card .year-wrap');
			return JSON.stringify({wide: wrap.scrollWidth, room: wrap.clientWidth});
		})()`, &fit)

		if fit.Wide > fit.Room+1 {
			t.Errorf("at %dx%d (mobile: %v) the year is %.0fpx wide in %.0fpx, so December is out of view",
				size.w, size.h, size.mobile, fit.Wide, fit.Room)
		}
	}
}

// The year is as wide as the table under it, its tiles still square, and each
// month's name still over the week it begins in.
//
// Asked for by the maintainer on 2026-12-02: a tile was twelve pixels at every
// width, so on a desktop the year took 742 pixels of a card whose table ran its
// whole width, and stood beside an empty strip.
func TestTheYearIsAsWideAsTheTableUnderIt(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.run("a desktop", chromedp.EmulateViewport(1280, 900))
	p.readyWorker()

	p.run("open the overtime", p.click(`.tab[data-view="overtime"]`),
		p.click(`#overtime-tabs [data-card-tab="year"]`),
		chromedp.WaitVisible("#year-card", chromedp.ByID))
	p.waitForNode("#year-tiles .year-tile")

	var year struct {
		Left       float64  `json:"left"`
		Right      float64  `json:"right"`
		TableLeft  float64  `json:"tableLeft"`
		TableRight float64  `json:"tableRight"`
		Tile       float64  `json:"tile"`
		Square     bool     `json:"square"`
		Misplaced  []string `json:"misplaced"`
	}

	p.evalJSON(`JSON.stringify((() => {
		const box = (node) => node.getBoundingClientRect();
		const tiles = [...document.querySelectorAll('#year-tiles .year-tile')];
		const table = box(document.querySelector('#table-year'));
		const first = box(tiles[0]);
		const lead = tiles.findIndex((tile) => !tile.classList.contains('outside'));
		const shown = Number(document.querySelector('#year-this').textContent);
		const misplaced = [...document.querySelectorAll('#year-months > span')].map((label, m) => {
			const day = lead + Math.round((Date.UTC(shown, m, 1) - Date.UTC(shown, 0, 1)) / 86400000);
			const under = box(tiles[day]).left;
			return Math.abs(box(label).left - under) > 1
				? label.textContent + ' at ' + Math.round(box(label).left) + ' over a week at ' + Math.round(under) : '';
		}).filter(Boolean);
		return {
			left: first.left,
			right: box(tiles[tiles.length - 1]).right,
			tableLeft: table.left,
			tableRight: table.right,
			tile: first.width,
			square: Math.abs(first.width - first.height) < 0.5,
			misplaced,
		};
	})())`, &year)

	if year.Left-year.TableLeft > 2 || year.TableRight-year.Right > 2 {
		t.Errorf("the year runs from %.0f to %.0f over a table from %.0f to %.0f, want it as wide as the table",
			year.Left, year.Right, year.TableLeft, year.TableRight)
	}

	if !year.Square {
		t.Errorf("a tile is no longer square at %.1fpx wide", year.Tile)
	}

	for _, label := range year.Misplaced {
		t.Errorf("a month's name stands apart from its first week: %s", label)
	}
}
