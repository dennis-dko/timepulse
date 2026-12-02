//go:build browser

package browser

import (
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// The account's name opens the appearance, the language and the way out, as
// the design the maintainer chose on 2026-11-27 has it: three controls beside a
// name made the bar too wide for the places to go on the same line. Using one
// of them leaves them open, because somebody changing the language may change
// the appearance next; a press elsewhere and Escape close them.
func TestTheAccountsNameOpensItsControls(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()
	p.run("a laptop", chromedp.EmulateViewport(1280, 900))

	controls := []string{"#theme-picker", "#language-picker", "#logout"}

	for _, control := range controls {
		if p.visible(control) {
			t.Errorf("%s is on the bar before the account's name is pressed", control)
		}
	}

	p.run("open the account", p.click("#who"))

	for _, control := range controls {
		if !p.visible(control) {
			t.Errorf("%s is not behind the account's name", control)
		}
	}

	if p.attr("#who", "aria-expanded") != "true" {
		t.Error("the account's name does not say that what it opens is open")
	}

	p.run("choose dark", p.chooseOption("#theme-picker", "dark"))

	if !p.visible("#language-picker") {
		t.Error("choosing an appearance closed what the language is still in")
	}

	p.run("press elsewhere", chromedp.MouseClickXY(20, 600))

	if p.visible("#theme-picker") || p.attr("#who", "aria-expanded") != "false" {
		t.Error("a press beside what the account's name opened left it open")
	}

	p.run("open it again", p.click("#who"))
	p.run("press escape", chromedp.KeyEvent("\u001b"))

	if p.visible("#theme-picker") {
		t.Error("Escape did not close what the account's name opened")
	}
}

// The account's role, beside its name in the bar and at the head of its
// controls, speaks the language just chosen. It was written once, before the new
// language's words had arrived, so after a switch from the account's own
// controls the bar said "Erika · User" on a German screen until the next
// reload - which is what the README's German calendar showed.
func TestTheAccountsRoleSpeaksTheLanguageChosen(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	for _, language := range []struct{ code, role, other string }{{"de", "Benutzer", "User"}, {"en", "User", "Benutzer"}} {
		p.chooseLanguage(language.code)

		for _, place := range []string{"#who", "#account-head"} {
			if said := p.text(place); !strings.Contains(said, language.role) || strings.Contains(said, language.other) {
				t.Errorf("in %s, %s says %q, want the role as %s", language.code, place, said, language.role)
			}
		}
	}
}
