//go:build browser

package browser

import (
	"strconv"
	"testing"

	"github.com/chromedp/chromedp"
)

// TestALinkStandsOutWhereverThePointerIs holds the links that act - "Customize
// dashboard", and the way from a tile to its screen - to what the maintainer
// asked for on 2026-12-02: that they stand out more. They were coloured words on
// the card, and the customize link was not drawn at all until the pointer came
// over the tiles.
func TestALinkStandsOutWhereverThePointerIs(t *testing.T) {
	t.Parallel()

	p := openWithBrowser(t, []chromedp.ExecAllocatorOption{aMouse})
	p.readyWorker()

	p.run("open the greeting", chromedp.Evaluate(`switchView('welcome')`, nil))
	p.waitShown("#glance-balance")

	p.pointAt("#site-footer")
	p.waitForOpacity("#dashboard-edit", "1")

	for _, link := range []string{"#dashboard-edit", "#welcome-week-open"} {
		var look struct {
			Background string `json:"background"`
			Weight     string `json:"weight"`
		}

		p.evalJSON(`JSON.stringify((() => {
			const style = getComputedStyle(document.querySelector('`+link+`'));
			return { background: style.backgroundColor, weight: style.fontWeight };
		})())`, &look)

		if look.Background == "rgba(0, 0, 0, 0)" {
			t.Errorf("%s is drawn as bare words on the card, with nothing behind them", link)
		}

		if weight, _ := strconv.Atoi(look.Weight); weight < 600 {
			t.Errorf("%s is set in weight %s, lighter than the labels around it", link, look.Weight)
		}
	}
}
