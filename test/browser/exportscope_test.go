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

	if rows := len(p.documentAsked(before, pdf).table(t, 0).Rows); rows != 10 {
		t.Errorf("the document of the page on screen holds %d projects, want the 10 on it", rows)
	}

	before = p.documentsAsked()
	p.run("everything as a document", p.exportAs(pdf, "all"))

	if rows := len(p.documentAsked(before, pdf).table(t, 0).Rows); rows != 12 {
		t.Errorf("the document of everything holds %d projects, want all 12", rows)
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

	if rows := len(p.documentAsked(before, "#wb-pdf").table(t, 0).Rows); rows != 10 {
		t.Errorf("the document of the page on screen holds %d entries, want the 10 on it", rows)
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
