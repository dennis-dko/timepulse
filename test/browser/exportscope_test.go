//go:build browser

package browser

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// An export that asks first: everything, or the page on screen.
//
// Asked for by the maintainer on 2026-11-30, for every card that imports and
// exports: pressing an export opens a small menu under it with the two, and
// choosing one exports it. The page is what the table is showing - for the
// tables the browser pages, the rows on screen; for the time entries, which
// the server pages, the listing's own window.

// exportAs presses an export that asks first and chooses everything ("all") or
// the page on screen ("page") from its menu.
func (p *page) exportAs(button, scope string) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		item := button + ` ~ .export-menu [data-scope="` + scope + `"]`

		if err := p.click(button).Do(ctx); err != nil {
			return err
		}

		return chromedp.Run(ctx,
			chromedp.WaitVisible(item, chromedp.ByQuery),
			chromedp.Click(item, chromedp.ByQuery))
	})
}

// export presses an export and chooses everything where it asks first, which is
// what a press made before every export of a list asked - for a case that walks
// exports of both kinds.
func (p *page) export(button string) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		if err := p.click(button).Do(ctx); err != nil {
			return err
		}

		var asks bool

		if err := chromedp.Evaluate(`document.querySelector('`+button+`').getAttribute('aria-haspopup') === 'menu'`,
			&asks).Do(ctx); err != nil || !asks {
			return err
		}

		item := button + ` ~ .export-menu [data-scope="all"]`

		return chromedp.Run(ctx,
			chromedp.WaitVisible(item, chromedp.ByQuery),
			chromedp.Click(item, chromedp.ByQuery))
	})
}

// exportsAsked is every address the page has fetched that contains part, in the
// order it fetched them.
func (p *page) exportsAsked(part string) []string {
	p.t.Helper()

	var asked []string

	p.evalJSON(fmt.Sprintf(`JSON.stringify(performance.getEntriesByType('resource')
		.map((entry) => entry.name).filter((name) => name.includes(%q)))`, part), &asked)

	return asked
}

func TestAnExportAsksForEverythingOrThePageOnScreen(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	for i := 1; i <= 12; i++ {
		if status := p.askThePage("POST", "/projects",
			fmt.Sprintf(`JSON.stringify({ name: 'Project %02d', startDate: '2026-09-01' })`, i)); status != "201" {
			t.Fatalf("creating project %d answered %s", i, status)
		}
	}

	const card = `#view-projects .card:has(input[type="file"])`
	const pdf = card + ` [data-i18n="action.exportPdf"]`
	const xlsx = card + ` [data-i18n="wb.export"]`

	p.run("open the projects", p.click(`.tab[data-view="projects"]`),
		chromedp.Evaluate(`refreshAll()`, nil))
	p.waitForRows("#table-projects tbody tr", 12)
	p.run("show ten a page", p.chooseOption(card+` .pager select.pager-size`, "10"))
	p.waitForRows("#table-projects tbody tr", 10)
	p.catchDocuments()

	// Pressed, the export asks rather than exports.
	before := p.documentsAsked()

	p.run("press the document's export", p.click(pdf))

	var menu struct {
		Items    []string `json:"items"`
		Expanded string   `json:"expanded"`
		Role     string   `json:"role"`
	}

	p.evalJSON(`JSON.stringify((() => {
		const button = document.querySelector('`+pdf+`');
		const menu = button.parentElement.querySelector('.export-menu');

		return {
			items: [...menu.querySelectorAll('[role="menuitem"]')].filter((item) => item.offsetParent !== null).map((item) => item.textContent.trim()),
			expanded: button.getAttribute('aria-expanded'),
			role: menu.getAttribute('role'),
		};
	})())`, &menu)

	if strings.Join(menu.Items, "|") != "Everything|Current page" || menu.Expanded != "true" || menu.Role != "menu" {
		t.Errorf("pressing the export shows %+v, want a menu of Everything and Current page, said to be open", menu)
	}

	if p.documentsAsked() != before {
		t.Error("pressing the export exported before anything was chosen")
	}

	p.run("close it", chromedp.KeyEvent("\u001b"))

	if p.visible(card + " .export-menu") {
		t.Error("Escape left the menu open")
	}

	// The page on screen, and everything.
	before = p.documentsAsked()
	p.run("the page as a document", p.exportAs(pdf, "page"))

	page := p.documentAsked(before, pdf)

	if rows := len(page.table(t, 0).Rows); rows != 10 {
		t.Errorf("the document of the page on screen holds %d projects, want the 10 on it", rows)
	}

	if !strings.Contains(page.Subtitle, "Page 1 of 2") {
		t.Errorf("the document of the page is headed %q, which does not say it is page 1 of 2", page.Subtitle)
	}

	before = p.documentsAsked()
	p.run("everything as a document", p.exportAs(pdf, "all"))

	all := p.documentAsked(before, pdf)

	if rows := len(all.table(t, 0).Rows); rows != 12 {
		t.Errorf("the document of everything holds %d projects, want all 12", rows)
	}

	if strings.Contains(all.Subtitle, "Page") {
		t.Errorf("the document of everything is headed %q, as though it were a page", all.Subtitle)
	}

	// The workbook of the page names the records on it.
	p.run("the page as a workbook", p.exportAs(xlsx, "page"))
	p.waitEvaluates("the workbook was asked for",
		`String(performance.getEntriesByType('resource').some((entry) => entry.name.includes('/projects/export')))`, "true")

	asked := p.exportsAsked("/projects/export")
	query := asked[len(asked)-1]

	_, ids, _ := strings.Cut(query, "ids=")
	ids, _, _ = strings.Cut(ids, "&")

	if count := len(strings.Split(ids, ",")); ids == "" || count != 10 {
		t.Errorf("the workbook of the page was asked for as %q, want the ids of the 10 projects on it", query)
	}
}

func TestTheTimeEntriesExportThePageTheListShows(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	for day := 1; day <= 12; day++ {
		if status := p.askThePage("POST", "/timesheets",
			fmt.Sprintf(`JSON.stringify({ date: '2026-08-%02d', durationHours: 1, description: 'Day %d' })`, day, day)); status != "201" {
			t.Fatalf("booking day %d answered %s", day, status)
		}
	}

	p.run("open the entries", p.click(`.tab[data-view="timesheets"]`),
		p.click(`#timesheets-tabs [data-card-tab="entries"]`),
		chromedp.WaitVisible("#wb-actions", chromedp.ByID),
		chromedp.Evaluate(`document.querySelector('#filter-ts-from').value = ''; loadTimesheets()`, nil))
	p.waitForRows("#table-timesheets tbody tr", 12)
	p.run("show ten a page", p.chooseOption(`.card:has(#table-timesheets) .pager select.pager-size`, "10"))
	p.waitForRows("#table-timesheets tbody tr", 10)
	p.catchDocuments()

	before := p.documentsAsked()
	p.run("the page as a document", p.exportAs("#wb-pdf", "page"))

	page := p.documentAsked(before, "#wb-pdf")

	if rows := len(page.table(t, 0).Rows); rows != 10 {
		t.Errorf("the document of the page on screen holds %d entries, want the 10 on it", rows)
	}

	if !strings.Contains(page.Subtitle, "Page 1 of 2") {
		t.Errorf("the document of the page is headed %q, which does not say it is page 1 of 2", page.Subtitle)
	}

	before = p.documentsAsked()
	p.run("everything as a document", p.exportAs("#wb-pdf", "all"))

	if rows := len(p.documentAsked(before, "#wb-pdf").table(t, 0).Rows); rows != 12 {
		t.Errorf("the document of everything holds %d entries, want all 12", rows)
	}

	p.run("the page as a workbook", p.exportAs("#wb-export", "page"))
	p.waitEvaluates("the workbook was asked for",
		`String(performance.getEntriesByType('resource').some((entry) => entry.name.includes('/timesheets/export')))`, "true")

	asked := p.exportsAsked("/timesheets/export")

	if query := asked[len(asked)-1]; !strings.Contains(query, "limit=10") || !strings.Contains(query, "offset=0") {
		t.Errorf("the workbook of the page was asked for as %q, want the list's window of 10 from 0", query)
	}
}

// noPages names the exports that do not ask, each with its reason. An export
// asks for everything or the page only where a table on its screen shows a page
// at a time; elsewhere the two choices would be the same file.
var noPages = map[string]string{
	"statistics-pdf":  "charts of the whole period, with no table to page",
	"statistics-xlsx": "the figures the statistics' charts are drawn from, with no table to page",
	"year-pdf":        "twelve months against the year before, a table that never pages",
	"year-xlsx":       "twelve months against the year before, a table that never pages",
	"vacation-pdf":    "the leave of the year on its card, read from the server rather than off a table",
	"vacation-xlsx":   "the leave of the year on its card, read from the server rather than off a table",
}

// Every export of a list asks for everything or the page on screen.
//
// Asked for by the maintainer on 2026-12-01, after the cards that import had
// it: the rest of the exports as well. Read off the page rather than listed
// here, so an export added later asks too, or is named in noPages with why not.
func TestEveryExportOfAPagedListAsksForEverythingOrThePage(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()

	var exports []struct {
		Name string `json:"name"`
		Asks bool   `json:"asks"`
	}

	p.evalJSON(`JSON.stringify([...document.querySelectorAll('button[data-i18n="action.exportPdf"], button[data-i18n="wb.export"]')]
		.map((button) => ({
			name: button.id || (button.closest('.card')?.querySelector('table')?.id ?? '?') + ' ' + button.dataset.i18n,
			asks: button.getAttribute('aria-haspopup') === 'menu',
		})))`, &exports)

	// Fewer than there are means the selector has stopped finding them, and a
	// case that finds none passes over every export in silence.
	if len(exports) < 24 {
		t.Fatalf("found %d exports on the page, fewer than there are: %+v", len(exports), exports)
	}

	seen := map[string]bool{}

	for _, export := range exports {
		reason, named := noPages[export.Name]
		seen[export.Name] = true

		switch {
		case !export.Asks && !named:
			t.Errorf("%s exports without asking for everything or the page, and noPages does not say why", export.Name)
		case export.Asks && named:
			t.Errorf("%s asks for everything or the page, and noPages says it has none: %s", export.Name, reason)
		}
	}

	for name := range noPages {
		if !seen[name] {
			t.Errorf("noPages names %s, which is not an export on the page any more", name)
		}
	}
}

// A document of the page on screen says which page it is.
//
// A long list shows a page at a time, and a document of the page somebody is on
// leaves the rest out on purpose - which it says, in the words of the pager under
// the table, rather than looking like the whole list. The days away stand in for
// every list the browser pages.
func TestADocumentOfThePageSaysWhichPageItIs(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	var recorded int

	p.awaitJSON(`(async () => {
		const year = Number(todayISO().slice(0, 4));
		const days = await api('/me/absences', { method: 'POST', body: JSON.stringify({
			from: year + '-03-02', to: year + '-03-20', kind: 'sick',
		}) });
		await loadAbsences();
		return (days?.items ?? []).length;
	})()`, &recorded)

	if recorded <= 10 {
		t.Fatalf("%d days away were recorded, which is not more than a page of ten", recorded)
	}

	p.showView("calendar")
	p.showTabOf("#absence-card")
	p.run("show ten a page", p.chooseOption(`#absence-card .pager select.pager-size`, "10"))
	p.waitForRows("#table-absences tbody tr", 10)
	p.run("turn to the last page", p.click(`#absence-card .pager [data-page="last"]`))
	p.waitForRows("#table-absences tbody tr", recorded-10)
	p.catchDocuments()

	before := p.documentsAsked()
	p.run("the page as a document", p.exportAs("#absence-pdf", "page"))

	page := p.documentAsked(before, "#absence-pdf")

	if rows := len(page.table(t, 0).Rows); rows != recorded-10 {
		t.Errorf("the document of the last page holds %d days, want the %d on it", rows, recorded-10)
	}

	if !strings.Contains(page.Subtitle, "Page 2 of 2") {
		t.Errorf("the document of the last page is headed %q, which does not say it is page 2 of 2", page.Subtitle)
	}

	before = p.documentsAsked()
	p.run("everything as a document", p.exportAs("#absence-pdf", "all"))

	all := p.documentAsked(before, "#absence-pdf")

	if rows := len(all.table(t, 0).Rows); rows != recorded {
		t.Errorf("the document of everything holds %d days, want all %d", rows, recorded)
	}

	if strings.Contains(all.Subtitle, "Page") {
		t.Errorf("the document of everything is headed %q, as though it were a page", all.Subtitle)
	}
}

// The change log's page is the window the server sent, and its document says
// so rather than claiming to be the newest changes.
//
// The log is paged by the server, so the page on screen is one request for its
// window, as the time entries' is. Its document of everything says "the newest
// n of m" when the log is longer than a document holds, which of a page further
// back would be untrue.
func TestTheChangeLogExportsThePageItShows(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()

	var total int

	p.awaitJSON(`(async () => {
		for (let i = 1; i <= 12; i++) {
			await api('/users', { method: 'POST', body: JSON.stringify({
				name: 'Person ' + i, email: 'person' + i + '@example.com', role: 'user', password: 'person-password-' + i,
			}) });
		}
		await loadChanges();
		return (await api('/admin/changes?limit=1')).totalCount;
	})()`, &total)

	if total <= 10 {
		t.Fatalf("the log holds %d changes, which is not more than a page of ten", total)
	}

	p.showView("admin")
	p.showTabOf("#changes-card")
	p.run("show ten a page", p.chooseOption(`#changes-card .pager select.pager-size`, "10"))
	p.waitForRows("#table-changes tbody tr", 10)
	p.catchDocuments()

	before := p.documentsAsked()
	p.run("the page as a document", p.exportAs("#changes-pdf", "page"))

	page := p.documentAsked(before, "#changes-pdf")
	pages := (total + 9) / 10

	if rows := len(page.table(t, 0).Rows); rows != 10 {
		t.Errorf("the document of the page holds %d changes, want the 10 on it", rows)
	}

	if want := fmt.Sprintf("Page 1 of %d", pages); !strings.Contains(page.Subtitle, want) {
		t.Errorf("the document of the page is headed %q, which does not say %q", page.Subtitle, want)
	}

	// "Newest first" is the order, which holds for a page as well; "the newest
	// 10 of 13" is a claim about which changes these are, which does not.
	if caption := page.Sections[0].Caption; strings.HasPrefix(caption, "The newest") || strings.HasPrefix(caption, "The oldest") {
		t.Errorf("the document of a page says %q, as though it were the newest changes rather than a page", caption)
	}

	before = p.documentsAsked()
	p.run("everything as a document", p.exportAs("#changes-pdf", "all"))

	if rows := len(p.documentAsked(before, "#changes-pdf").table(t, 0).Rows); rows != total {
		t.Errorf("the document of everything holds %d changes, want all %d", rows, total)
	}
}

// A workbook the server writes is everything; the page is the screen's.
//
// The working time leaves as a workbook the server writes, with its figures
// typed, and that stays what everything is. The page on screen is not a file an
// import reads back, so it leaves as the screen's own workbook of the page, the
// way the report's and the overtime's always have, rather than as a second way
// of asking the server.
func TestAWorkbookOfThePageIsTheScreensOwn(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	// Twelve booked days last month: the table lists a day that has a record or
	// a booking, and a month only just begun may have too few of them for a page.
	p.awaitJSON(`(async () => {
		const today = new Date(todayISO() + 'T00:00:00');
		const month = new Date(today.getFullYear(), today.getMonth() - 1, 1);
		const pad = (n) => String(n).padStart(2, '0');
		for (let day = 2; day <= 13; day++) {
			await api('/timesheets', { method: 'POST', body: JSON.stringify({
				date: month.getFullYear() + '-' + pad(month.getMonth() + 1) + '-' + pad(day), durationHours: 1,
			}) });
		}
		return true;
	})()`, nil)

	p.showView("calendar")
	p.showTabOf("#calendar-prev")

	shown := p.waitForCalendarMonth(t, "")

	p.run("go back a month", p.click("#calendar-prev"))
	p.waitForCalendarMonth(t, shown)
	p.showTabOf("#workday-card")
	p.waitFor("last month's days", func() bool { return p.count("#workday-card .pager select.pager-size") > 0 })
	p.run("show ten a page", p.chooseOption(`#workday-card .pager select.pager-size`, "10"))
	p.waitForRows("#table-workdays tbody tr", 10)

	screens := len(p.exportsAsked("/exports/workbook"))
	servers := len(p.exportsAsked("/me/workdays/export"))

	p.run("the page as a workbook", p.exportAs("#workday-xlsx", "page"))
	p.waitFor("the screen's workbook", func() bool { return len(p.exportsAsked("/exports/workbook")) > screens })

	if asked := len(p.exportsAsked("/me/workdays/export")); asked != servers {
		t.Errorf("the workbook of the page was asked of the server, which writes the whole month")
	}

	p.run("everything as a workbook", p.exportAs("#workday-xlsx", "all"))
	p.waitFor("the server's workbook", func() bool { return len(p.exportsAsked("/me/workdays/export")) > servers })
}
