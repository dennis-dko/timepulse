//go:build browser

package browser

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// A tile its owner does not need is put away with its eye and, while the
// dashboard is being customized, keeps its place under a pale ground with the
// closed eye that brings it back. It stays away on the next visit and on any
// other device - it is kept on the account - and the original arrangement
// brings every tile back. How it is all done is said on a ground of its own.
//
// Asked for by the maintainer on 2026-12-02: a tile put away left the board for
// a list of links under "Put away:", away from where it had stood, and the
// sentence saying how stood muted under the tiles, easy to miss.
func TestATileCanBePutAwayAndBroughtBack(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	// keptAway waits for the account to keep exactly these tiles put away.
	keptAway := func(want ...string) {
		t.Helper()

		var got []string

		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
			p.awaitJSON(`api('/me').then((me) => me.user.dashboard.filter((entry) => entry.startsWith('-')))`, &got)

			if slices.Equal(got, want) {
				return
			}
		}

		t.Errorf("the account keeps %v put away, want %v", got, want)
	}

	p.run("open the greeting", p.click("#app-title"),
		chromedp.WaitVisible("#glance-leave", chromedp.ByID))
	p.atRest()
	p.run("customize the dashboard", p.click("#dashboard-edit"))

	var ground string

	p.run("read the hint's ground", chromedp.Evaluate(`(() => {
		const hint = document.querySelector('#dashboard-foot .callout');
		return hint ? getComputedStyle(hint).backgroundColor : 'none';
	})()`, &ground))

	if ground == "none" || ground == "rgba(0, 0, 0, 0)" {
		t.Errorf("how the tiles are arranged and put away is said on %s, want a ground of its own", ground)
	}

	placeOf := func(name string) int {
		var at int

		p.run("find the "+name, chromedp.Evaluate(fmt.Sprintf(`[...document.querySelectorAll('#dashboard > .tile')]
			.filter((tile) => !tile.hidden).findIndex((tile) => tile.dataset.tile === %q)`, name), &at))

		return at
	}

	before := placeOf("leave")

	p.run("put the leave away", p.click("#tile-hide-leave"))

	// While the dashboard is being customized it keeps its place, marked as put
	// away under a pale ground, with the way to bring it back on it.
	var away struct {
		Shown  bool   `json:"shown"`
		Marked bool   `json:"marked"`
		Back   bool   `json:"back"`
		Ground string `json:"ground"`
		List   bool   `json:"list"`
	}

	p.evalJSON(`JSON.stringify((() => {
		const tile = document.querySelector('#glance-leave');
		const back = document.querySelector('#tile-show-leave');
		return {
			shown: tile.getBoundingClientRect().height > 0,
			marked: tile.classList.contains('put-away'),
			back: Boolean(back) && back.getBoundingClientRect().width > 0,
			ground: getComputedStyle(tile, '::after').backgroundColor,
			list: document.querySelector('#dashboard-put-away') !== null,
		};
	})())`, &away)

	if !away.Shown || !away.Marked || !away.Back || away.Ground == "rgba(0, 0, 0, 0)" || away.List {
		t.Fatalf("while customizing, the leave tile put away is shown %v, marked %v, offers itself back %v on %s; "+
			"a list of tiles put away is there %v - want it in its place, marked, with its way back, and no list",
			away.Shown, away.Marked, away.Back, away.Ground, away.List)
	}

	if at := placeOf("leave"); at != before {
		t.Errorf("the leave tile put away stands at %d, want its place %d", at, before)
	}

	keptAway("-leave")

	// A move by the keyboard counts the tiles that stand, the one put away
	// included, so the balance moved on by a place lands after the leave rather
	// than jumping over it to land where nobody pressed it to.
	p.run("move the balance on by a place", chromedp.Focus("#tile-grip-balance", chromedp.ByID),
		chromedp.KeyEvent(kb.ArrowRight))

	if at, leave := placeOf("balance"), placeOf("leave"); at != leave+1 {
		t.Errorf("the balance moved on by a place stands at %d, want right after the leave put away at %d", at, leave)
	}

	p.run("finish customizing", p.click("#dashboard-edit"))

	if p.visible("#glance-leave") {
		t.Error("the leave tile put away is still on the greeting once customizing is done")
	}

	p.run("come back to the greeting", chromedp.Reload())
	p.settled()
	p.run("open the greeting", p.click("#app-title"),
		chromedp.WaitVisible("#glance-balance", chromedp.ByID))
	p.atRest()

	if p.visible("#glance-leave") {
		t.Error("the leave tile is up again after a reload, so putting it away was not kept")
	}

	p.run("customize it again", p.click("#dashboard-edit"))
	p.run("bring the leave back", p.click("#tile-show-leave"))
	p.waitFor("the leave tile to be back", func() bool {
		var back bool

		p.run("read the leave tile", chromedp.Evaluate(`!document.querySelector('#glance-leave').classList.contains('put-away')`, &back))

		return back
	})
	keptAway()

	p.run("put the balance away", p.click("#tile-hide-balance"))
	keptAway("-balance")

	p.run("go back to the original arrangement", p.click("#dashboard-reset"))
	p.waitFor("no tile to be put away", func() bool {
		var none bool

		p.run("look for a tile put away", chromedp.Evaluate(`document.querySelector('#dashboard > .tile.put-away') === null`, &none))

		return none
	})

	keptAway()
}
