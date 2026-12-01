//go:build browser

package browser

import (
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// A button turned off while its request runs gives the focus back afterwards.
//
// A focused button that becomes disabled loses the focus to the page. Somebody
// who pressed "Check for updates" or an export from the keyboard was afterwards
// nowhere, and the next Tab began again at the top of the page. The installer
// had the same fault, found first.

// focusAfterPressing presses a button from the keyboard and answers where the
// focus is once the button is back in service.
func (p *page) focusAfterPressing(button string) string {
	p.t.Helper()

	p.run("press "+button+" from the keyboard",
		chromedp.Focus(button, chromedp.ByQuery),
		chromedp.KeyEvent(kb.Enter))

	return p.focusOnceBack(button)
}

// focusAfterChoosing is focusAfterPressing for an export that asks first: its
// menu is opened and the choice made from the keyboard, and the chosen item goes
// with the menu - which is the moment the focus could be lost.
func (p *page) focusAfterChoosing(button, scope string) string {
	p.t.Helper()

	item := button + ` ~ .export-menu [data-scope="` + scope + `"]`

	p.run("open "+button+" and choose from the keyboard",
		chromedp.Focus(button, chromedp.ByQuery),
		chromedp.KeyEvent(kb.Enter),
		chromedp.WaitVisible(item, chromedp.ByQuery),
		chromedp.Focus(item, chromedp.ByQuery),
		chromedp.KeyEvent(kb.Enter))

	return p.focusOnceBack(button)
}

// focusOnceBack waits for a button to come back into service and answers where
// the focus is then.
func (p *page) focusOnceBack(button string) string {
	p.t.Helper()

	var back bool

	deadline := time.Now().Add(waitPatience)

	for time.Now().Before(deadline) {
		p.run("is "+button+" back", chromedp.Evaluate(
			`!document.querySelector('`+button+`').disabled`, &back))

		if back {
			break
		}

		time.Sleep(100 * time.Millisecond)
	}

	if !back {
		p.t.Fatalf("%s never came back into service", button)
	}

	var focused string

	p.run("where is the focus", chromedp.Evaluate(
		`document.activeElement ? '#' + document.activeElement.id : ''`, &focused))

	return focused
}

func TestCheckingForUpdatesGivesTheFocusBack(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()
	p.settleReleaseWatch()

	p.run("open Settings", p.click(`.tab[data-view="admin"]`),
		p.click(`#admin-tabs [data-card-tab="operation"]`),
		chromedp.WaitVisible("#update-check", chromedp.ByID))

	// An answer that takes a moment, as a feed on the other side of the world does.
	p.run("answer the check slowly", chromedp.Evaluate(`
		(() => {
			const server = api;
			api = (path, options) => path === '/settings/update/check'
				? new Promise((resolve) => setTimeout(() => resolve({ running: 'v1.0.0',
					latest: 'v1.0.0', newer: false, enabled: true, comparable: true,
					installable: true, available: true, restartable: true }), 300))
				: server(path, options);
			return 1;
		})()`, nil))

	if focused := p.focusAfterPressing("#update-check"); focused != "#update-check" {
		t.Errorf("after the check the focus is on %q rather than on the button that was "+
			"pressed", focused)
	}
}

func TestExportingADocumentGivesTheFocusBack(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	// An export that asks first, everything or the page: the choice is made in a
	// menu that goes as it is made, which is where the focus could be lost.
	p.run("open the entries", p.click(`.tab[data-view="timesheets"]`),
		p.click(`#timesheets-tabs [data-card-tab="entries"]`),
		chromedp.WaitVisible("#wb-pdf", chromedp.ByID))

	p.run("download slowly", chromedp.Evaluate(`
		(() => {
			downloadDocument = () => new Promise((resolve) => setTimeout(resolve, 300));
			return 1;
		})()`, nil))

	if focused := p.focusAfterChoosing("#wb-pdf", "all"); focused != "#wb-pdf" {
		t.Errorf("after the export the focus is on %q rather than on the button that was "+
			"pressed", focused)
	}
}
