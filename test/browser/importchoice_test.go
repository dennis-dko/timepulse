//go:build browser

package browser

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/dennis-dko/timepulse/internal/support/spreadsheet"
)

// A checked file ticks the rows that would do something, and only the ticked
// ones are written.
//
// Asked for by the maintainer on 2026-11-27, after asking what happens when the
// same file is imported a second time. A row that would change nothing, or record
// a time entry that is recorded already, starts unticked, so importing a file
// again writes nothing twice; a refused row cannot be ticked.

// previewRow is a row of an import's preview as somebody sees it.
type previewRow struct {
	Row      string `json:"row"`
	Ticked   bool   `json:"ticked"`
	Disabled bool   `json:"disabled"`
	Says     string `json:"says"`
}

// readPreview reads the rows of the preview a selector names, by their line in
// the file, every page of it: a long preview shows ten rows at a time.
func (p *page) readPreview(table string) map[string]previewRow {
	p.t.Helper()

	var rows []previewRow

	p.evalJSON(`JSON.stringify([...pagers.get(document.querySelector('`+table+`')).rows].map((line) => {
		const box = line.querySelector('.import-pick');
		const cells = [...line.cells];

		return {
			row: cells[1]?.textContent.trim() ?? '',
			ticked: Boolean(box?.checked),
			disabled: Boolean(box?.disabled),
			says: cells[cells.length - 1]?.textContent.trim() ?? '',
		};
	}))`, &rows)

	byLine := map[string]previewRow{}
	for _, row := range rows {
		byLine[row.Row] = row
	}

	return byLine
}

// writeBook puts a workbook where the browser can be handed it.
func writeBook(t *testing.T, name string, book []byte, err error) string {
	t.Helper()

	if err != nil {
		t.Fatalf("building %s: %v", name, err)
	}

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, book, 0o600); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}

	return path
}

// askThePage sends a request from the signed-in page and answers its status.
func (p *page) askThePage(method, path, body string) string {
	p.t.Helper()

	var status string

	p.run(method+" "+path, chromedp.Evaluate(fmt.Sprintf(`(async () => {
		const csrf = document.cookie.split(';').map(c => c.trim())
			.find(c => c.startsWith('timepulse_csrf='))?.slice('timepulse_csrf='.length) ?? '';
		const r = await fetch('/api/v1%s', {
			method: %q,
			credentials: 'same-origin',
			headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf },
			body: %s,
		});
		return String(r.status);
	})()`, path, method, body), &status, awaitPromise))

	return status
}

// expectAligned holds a preview's headings to its cells: as many of one as of
// the other. The tick boxes' heading was once removed by the selection a table
// gets for deleting rows, which took it for its own, and every heading then stood
// over the cell to the left of its column.
func (p *page) expectAligned(t *testing.T, table string) {
	t.Helper()

	var counts struct {
		Head int `json:"head"`
		Row  int `json:"row"`
	}

	p.evalJSON(`JSON.stringify({
		head: document.querySelector('`+table+` thead tr').cells.length,
		row: document.querySelector('`+table+` tbody tr').cells.length,
	})`, &counts)

	if counts.Head != counts.Row {
		t.Errorf("%s has %d headings over rows of %d cells", table, counts.Head, counts.Row)
	}
}

func expectRow(t *testing.T, rows map[string]previewRow, line string, ticked, disabled bool, says string) {
	t.Helper()

	row, ok := rows[line]

	switch {
	case !ok:
		t.Errorf("the preview has no row %s: %+v", line, rows)
	case row.Ticked != ticked || row.Disabled != disabled || row.Says != says:
		t.Errorf("row %s is ticked %v, can be ticked %v and says %q; want ticked %v, can be ticked %v, saying %q",
			line, row.Ticked, !row.Disabled, row.Says, ticked, !disabled, says)
	}
}

func TestAnEntryRecordedAlreadyStartsUntickedAndADayMakesRoomForTheTicked(t *testing.T) {
	t.Parallel()

	day := time.Date(2026, time.August, 3, 0, 0, 0, 0, time.UTC)

	book, err := spreadsheet.Write([]spreadsheet.Row{
		{Date: day, Hours: 4, Description: "Build"},
		{Date: day, Hours: 3, Description: "Review"},
	})
	file := writeBook(t, "entries.xlsx", book, err)

	p := open(t)
	p.readyWorker()

	// A day of eight hours, four of which are recorded already.
	var id string

	p.evalJSON(`JSON.stringify(String(me.user.id))`, &id)

	if status := p.askThePage("PUT", "/users/"+id+"/working-times", `JSON.stringify({ maxDailyHours: 8 })`); status != "200" {
		t.Fatalf("setting the day's ceiling answered %s", status)
	}

	if status := p.askThePage("POST", "/timesheets",
		`JSON.stringify({ date: '2026-08-03', durationHours: 4, description: 'Build' })`); status != "201" {
		t.Fatalf("booking the recorded hours answered %s", status)
	}

	p.run("check the file", p.click(`.tab[data-view="timesheets"]`),
		p.click(`#timesheets-tabs [data-card-tab="entries"]`),
		chromedp.WaitVisible("#wb-actions", chromedp.ByID),
		chromedp.SetUploadFiles("#wb-file", []string{file}, chromedp.ByQuery),
		p.click("#wb-preview"))

	// The first check counted the recorded four hours a second time and refused
	// the three new ones; asked again for what is ticked, they fit.
	p.waitEvaluates("the new hours fit once the recorded ones are left out", `(() => {
		const said = [...document.querySelectorAll('#table-workbook tbody tr')].map((line) => line.cells[line.cells.length - 1].textContent.trim());
		return said.join('|');
	})()`, "already recorded|new")

	p.expectAligned(t, "#table-workbook")

	rows := p.readPreview("#table-workbook")
	expectRow(t, rows, "2", false, false, "already recorded")
	expectRow(t, rows, "3", true, false, "new")

	// Ticked, the recorded four hours fill the day again, and the new ones cannot
	// be ticked - and come back ticked once the four are unticked, because
	// nobody unticked them.
	p.run("tick the recorded row", chromedp.Click(`#table-workbook tbody tr:first-child .import-pick`, chromedp.ByQuery))
	p.waitEvaluates("the day is full again", `String(document.querySelector('#table-workbook tbody tr:last-child .import-pick').disabled)`, "true")

	p.run("untick it again", chromedp.Click(`#table-workbook tbody tr:first-child .import-pick`, chromedp.ByQuery))
	p.waitEvaluates("the new hours are ticked again", `String(document.querySelector('#table-workbook tbody tr:last-child .import-pick').checked)`, "true")

	if said := p.text("#wb-summary"); said != "Chosen to import: 1 of 2" {
		t.Errorf("the card says %q, want what is chosen", said)
	}

	p.run("import", p.click("#wb-import"))
	p.waitGone("#wb-preview-wrap")

	var count int

	p.awaitJSON(`(async () => (await api('/timesheets?from=2026-08-03&to=2026-08-03'))?.items?.length ?? -1)()`, &count)

	if count != 2 {
		t.Errorf("the day holds %d entries after the import, want the recorded one and the one ticked", count)
	}
}

func TestAProjectRowThatChangesNothingStartsUnticked(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)

	book, err := spreadsheet.WriteProjects("en", []spreadsheet.ProjectRow{
		{Name: "Roof", StartDate: start},
		{Name: "Attic", StartDate: start},
	})
	file := writeBook(t, "projects.xlsx", book, err)

	p := open(t)
	p.readyWorker()

	if status := p.askThePage("POST", "/projects", `JSON.stringify({ name: 'Roof', startDate: '2026-09-01' })`); status != "201" {
		t.Fatalf("creating the project answered %s", status)
	}

	const card = `#view-projects .card:has(input[type="file"])`

	p.run("check the file", p.click(`.tab[data-view="projects"]`),
		chromedp.WaitVisible(card, chromedp.ByQuery),
		chromedp.SetUploadFiles(card+` input[type="file"]`, []string{file}, chromedp.ByQuery),
		p.click(card+` button[data-i18n="wb.preview"]`))
	p.waitForText(card+" table.import-preview tbody", "Attic")

	p.expectAligned(t, card+" table.import-preview")

	rows := p.readPreview(card + " table.import-preview")
	expectRow(t, rows, "2", false, false, "unchanged")
	expectRow(t, rows, "3", true, false, "new")

	// Nothing ticked, nothing to import.
	p.run("untick the new row", chromedp.Click(card+` tbody tr:last-child .import-pick`, chromedp.ByQuery))

	if p.visible(card + ` button[data-i18n="wb.import"]`) {
		t.Error("the import is offered with no row ticked")
	}

	// Every row, from the heading.
	p.run("tick every row", chromedp.Click(card+` thead .import-pick-all`, chromedp.ByQuery))

	if said := p.text(card + " p.muted:not([data-i18n])"); said != "Chosen to import: 2 of 2" {
		t.Errorf("the card says %q with every row ticked", said)
	}
}
