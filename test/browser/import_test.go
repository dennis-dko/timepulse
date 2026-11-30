//go:build browser

package browser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/dennis-dko/timepulse/internal/support/spreadsheet"
)

// The spreadsheet card: an export that downloads, and an import that shows what a
// file would do before it does it.
//
// The preview is the part worth driving in a browser. A file assembled by hand is
// wrong more often than it is right, and the whole point is that somebody sees
// which rows are refused and why, on screen. A refused row cannot be ticked, and
// the import writes the rows that are: since 2026-11-27 it is offered for the
// rest of the file rather than withheld until the whole file is clean, because
// what it will write is on screen and leaves nothing to guess.
func TestTheImportShowsWhatAFileWouldDoBeforeDoingIt(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	// A file with one good row and one that no ceiling allows, written through the
	// same writer the export uses.
	book, err := spreadsheet.Write([]spreadsheet.Row{
		{Date: time.Now(), Hours: 2, Description: "This one is fine"},
		{Date: time.Now().AddDate(0, 0, 1), Hours: 30, Description: "This one is not"},
	})
	if err != nil {
		t.Fatalf("building the workbook: %v", err)
	}

	path := filepath.Join(t.TempDir(), "entries.xlsx")
	if err := os.WriteFile(path, book, 0o600); err != nil {
		t.Fatalf("writing the workbook: %v", err)
	}

	p.run("choose the file",
		chromedp.Click(`.tab[data-view="timesheets"]`, chromedp.ByQuery),
		chromedp.Click(`#timesheets-tabs [data-card-tab="entries"]`, chromedp.ByQuery),
		chromedp.WaitVisible("#wb-actions", chromedp.ByID),
		chromedp.SetUploadFiles("#wb-file", []string{path}, chromedp.ByQuery),
	)

	p.waitShown("#wb-preview")

	if !p.visible("#wb-preview") {
		t.Fatal("choosing a file did not offer to check it")
	}

	p.run("check the file", p.click("#wb-preview"),
		chromedp.WaitVisible("#wb-preview-wrap", chromedp.ByID))

	deadline := time.Now().Add(waitPatience)
	for time.Now().Before(deadline) {
		if strings.Contains(p.text("#table-workbook tbody"), "This one is fine") {
			break
		}

		time.Sleep(200 * time.Millisecond)
	}

	shown := p.text("#table-workbook tbody")

	if !strings.Contains(shown, "This one is fine") {
		t.Fatalf("the preview does not show the file's rows: %q\n\napplication log:\n%s",
			shown, p.app.Log())
	}

	// The refused row says why, on its own line.
	var rejected int

	p.run("count the refused rows", chromedp.Evaluate(
		`document.querySelectorAll('#table-workbook tbody tr.rejected').length`, &rejected))

	if rejected != 1 {
		t.Errorf("%d row(s) are marked as refused, want 1", rejected)
	}

	if summary := p.text("#wb-summary"); !strings.Contains(summary, "1") {
		t.Errorf("the summary does not say how many rows are usable: %q", summary)
	}

	// The refused row cannot be ticked, and the import is offered for the row that
	// can be written.
	var refused struct {
		Ticked   bool `json:"ticked"`
		Disabled bool `json:"disabled"`
	}

	p.evalJSON(`JSON.stringify((() => {
		const box = document.querySelector('#table-workbook tbody tr.rejected .import-pick');
		return { ticked: Boolean(box?.checked), disabled: Boolean(box?.disabled) };
	})())`, &refused)

	if refused.Ticked || !refused.Disabled {
		t.Errorf("the refused row is ticked %v and can be ticked %v, want neither", refused.Ticked, !refused.Disabled)
	}

	if !p.visible("#wb-import") {
		t.Error("the import is not offered for the row of the file that can be written")
	}

	// Nothing was written by looking.
	if entries := p.text("#table-timesheets tbody"); strings.Contains(entries, "This one is fine") {
		t.Error("the preview created entries")
	}

	// And importing writes the row that is ticked, and not the refused one.
	p.run("import the file", p.click("#wb-import"))

	deadline = time.Now().Add(waitPatience)
	for time.Now().Before(deadline) && !strings.Contains(p.text("#table-timesheets tbody"), "This one is fine") {
		time.Sleep(300 * time.Millisecond)
	}

	if entries := p.text("#table-timesheets tbody"); !strings.Contains(entries, "This one is fine") ||
		strings.Contains(entries, "This one is not") {
		t.Errorf("after importing the file the entries read %q, want the ticked row and not the refused one", entries)
	}

	// A clean file is offered, and goes through.
	clean, err := spreadsheet.Write([]spreadsheet.Row{
		{Date: time.Now(), Hours: 2, Description: "Imported from a file"},
	})
	if err != nil {
		t.Fatalf("building the second workbook: %v", err)
	}

	cleanPath := filepath.Join(t.TempDir(), "clean.xlsx")
	if err := os.WriteFile(cleanPath, clean, 0o600); err != nil {
		t.Fatalf("writing the second workbook: %v", err)
	}

	p.run("choose a clean file",
		chromedp.SetUploadFiles("#wb-file", []string{cleanPath}, chromedp.ByQuery))

	time.Sleep(300 * time.Millisecond)

	p.run("check it", p.click("#wb-preview"),
		chromedp.WaitVisible("#wb-import", chromedp.ByID))

	p.run("import it", p.click("#wb-import"))

	// Said once, and saying what was imported: there were two notices, the
	// second "1 entries created".
	p.waitForText("#toast", "Entries imported: 1")

	deadline = time.Now().Add(waitPatience)
	for time.Now().Before(deadline) {
		if strings.Contains(p.text("#table-timesheets tbody"), "Imported from a file") {
			return
		}

		time.Sleep(300 * time.Millisecond)
	}

	t.Fatalf("the imported entry never reached the table\n\ntable:\n%s\n\napplication log:\n%s",
		p.text("#table-timesheets tbody"), p.app.Log())
}
