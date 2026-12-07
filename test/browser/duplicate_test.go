//go:build browser

package browser

import (
	"fmt"
	"testing"

	"github.com/chromedp/chromedp"
)

// fillTheBookingForm puts a booking into the form without sending it.
func (p *page) fillTheBookingForm(hours, description string) {
	p.t.Helper()

	p.run("open the booking form", chromedp.Evaluate(`switchView('timesheets'); chooseBookingWay('form'); true`, nil))
	p.showTabOf("#form-timesheet")
	p.run("fill the booking form", chromedp.Evaluate(`(() => {
		const form = document.querySelector('#form-timesheet');
		form.elements.durationHours.value = '`+hours+`';
		form.elements.description.value = '`+description+`';
		return true;
	})()`, nil))
}

// waitForNotice waits for a notice of a kind saying a sentence, wherever it
// stands in the stack: the first notice of that kind may be an earlier one.
func (p *page) waitForNotice(kind, message string) {
	p.t.Helper()

	// Without words this would be waiting for nothing in particular, which any
	// notice satisfies - or none, as a search for an empty text did.
	if message == "" {
		p.t.Fatalf("asked to wait for a %s notice with no words", kind)
	}

	p.waitEvaluates("a "+kind+" notice saying "+message, fmt.Sprintf(
		`String([...document.querySelectorAll('#toast .toast-note.%s')].some((note) => note.dataset.message === %q))`,
		kind, message), "true")
}

// TestATemplateKeptAgainIsSaidToBeThere holds the booking form's "Save as a
// template" to what the maintainer asked for on 2026-12-02: the same template
// saved again says it is there already. It said "Saved as a template" both
// times, and somebody who saved a template just chosen from the list believed
// they now had two.
func TestATemplateKeptAgainIsSaidToBeThere(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.chooseLanguage("de")

	var words struct {
		Saved  string `json:"saved"`
		Exists string `json:"exists"`
	}

	p.evalJSON(`JSON.stringify({ saved: t('tpl.saved', ''), exists: t('tpl.exists', '') })`, &words)

	p.fillTheBookingForm("0.25", "Daily")

	// An earlier notice still being read when the answer comes, as the answer to
	// choosing the language above can be. Notices stack, and each stays for as
	// long as its sentence takes to read, so a longer one shown first outlasts a
	// shorter one shown after it, and the first notice of a kind is not the
	// answer. Shown here rather than left to the timing of the language's answer,
	// which failed this case once that answer came in German, a longer sentence
	// than the English before it.
	p.run("leave an earlier notice up", chromedp.Evaluate(`toast('An earlier notice, still being read `+
		`while the template is kept, as the answer to choosing a language can be.', 'ok'); true`, nil))

	p.run("keep it as a template", p.click("#ts-template-save"))
	p.waitForNotice("ok", words.Saved)

	p.run("keep it again", p.click("#ts-template-save"))
	p.waitForNotice("info", words.Exists)

	var kept int

	p.awaitJSON(`(async () => (await api('/me/templates')).items.length)()`, &kept)

	if kept != 1 {
		t.Errorf("%d templates are kept after saving the same one twice, want one", kept)
	}
}

// TestATwinIsAskedAboutBeforeItIsBooked holds the booking form to the other half
// of the same request: the same entry on the same day is asked about before it
// is booked again, booked when somebody says so, and not booked when they do
// not.
func TestATwinIsAskedAboutBeforeItIsBooked(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.chooseLanguage("de")

	booked := func() int {
		var count int

		p.awaitJSON(`(async () => (await api('/timesheets')).items.length)()`, &count)

		return count
	}

	var title string

	p.evalJSON(`JSON.stringify(t('ts.twinTitle', ''))`, &title)

	p.fillTheBookingForm("1.5", "Release")
	p.run("book it", p.click(`#form-timesheet button[type="submit"]`))
	p.waitFor("the first booking", func() bool { return booked() == 1 })

	p.fillTheBookingForm("1.5", "Release")
	p.run("book the same again", p.click(`#form-timesheet button[type="submit"]`),
		chromedp.WaitVisible(".confirm-overlay", chromedp.ByQuery))
	p.waitForText(".confirm-overlay", title)
	p.run("decline", p.click(`.confirm-actions button.secondary`))
	p.waitGone(".confirm-overlay")

	if n := booked(); n != 1 {
		t.Errorf("declining the second booking left %d entries, want 1", n)
	}

	p.run("book the same once more", p.click(`#form-timesheet button[type="submit"]`),
		chromedp.WaitVisible(".confirm-overlay", chromedp.ByQuery))
	p.run("book it again", p.click(`.confirm-actions .confirm-proceed`))
	p.waitGone(".confirm-overlay")
	p.waitFor("the twin to be booked", func() bool { return booked() == 2 })
}
