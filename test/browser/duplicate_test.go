//go:build browser

package browser

import (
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
	p.run("keep it as a template", p.click("#ts-template-save"))
	p.waitForText("#toast .toast-note.ok", words.Saved)

	p.run("keep it again", p.click("#ts-template-save"))
	p.waitForText("#toast .toast-note.info", words.Exists)

	var kept int

	p.awaitJSON(`(async () => (await api('/me/templates')).items.length)()`, &kept)

	if kept != 1 {
		t.Errorf("%d templates are kept after saving the same one twice, want one", kept)
	}
}
