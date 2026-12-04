//go:build browser

package browser

import (
	"fmt"
	"testing"

	"github.com/chromedp/chromedp"
)

// The appearance and the language are chosen on My account's Profile tab,
// beside the picture, and the account's menu holds only where to go and the way
// out - on a wide screen under the round, and on a telephone in More's sheet.
//
// Moved there by the maintainer on 2026-12-04: they are settings of the
// account, as its picture is, and the menu is for going somewhere.
func TestTheAppearanceAndTheLanguageAreChosenOnMyAccountsProfile(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.run("a laptop", chromedp.EmulateViewport(1280, 900))

	pickers := jsStrings([]string{"#theme-picker", "#language-picker"})

	heldBy := func(where string) []string {
		t.Helper()

		var found []string

		p.run("look in "+where, chromedp.Evaluate(fmt.Sprintf(`%s.filter((picker) =>
			document.querySelector(%q).contains(document.querySelector(picker)))`, pickers, where), &found))

		return found
	}

	if found := heldBy("#topbar-controls"); len(found) > 0 {
		t.Errorf("the account's menu still holds %v", found)
	}

	p.run("open My account", p.openFromTheAccount("settings"))
	p.run("open its profile", p.click(`#settings-tabs [data-card-tab="profile"]`))

	var card struct {
		Holds bool `json:"holds"`
		Shown bool `json:"shown"`
	}

	p.evalJSON(fmt.Sprintf(`JSON.stringify((() => {
		const card = document.querySelector('#appearance-card');
		const pickers = %s.map((picker) => document.querySelector(picker));

		return {
			holds: Boolean(card) && pickers.every((picker) => card.contains(picker)),
			shown: pickers.every((picker) => picker.checkVisibility()),
		};
	})())`, pickers), &card)

	if !card.Holds || !card.Shown {
		t.Errorf("My account's profile holds the appearance and the language %v and shows them %v, want both",
			card.Holds, card.Shown)
	}

	// Chosen there, it takes hold.
	p.run("choose dark", p.chooseOption("#theme-picker", "dark"))
	p.waitEvaluates("the dark appearance", `document.documentElement.dataset.themePreference`, "dark")

	// And More's sheet on a telephone holds them no longer either.
	p.run("a telephone", chromedp.EmulateViewport(390, 844, chromedp.EmulateMobile, chromedp.EmulateTouch))
	p.run("open More", p.click("#nav-toggle"))

	if found := heldBy("#tabs"); len(found) > 0 {
		t.Errorf("More's sheet still holds %v", found)
	}
}
