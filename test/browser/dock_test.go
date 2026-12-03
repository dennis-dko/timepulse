//go:build browser

package browser

import (
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// On a telephone the places to go are a dock at the foot of the screen: the
// greeting, the week, the stopwatch in the middle, the calendar, and More, which
// opens every other place above it.
//
// The maintainer chose it on 2026-12-01 from four drawn ways to do it, in place
// of the burger at the top of the screen: the places used most are one press
// away where a thumb reaches, and the stopwatch - what a telephone is mostly
// for here - starts and stops from the middle of it. More is the navigation's
// own toggle, so what it opens is the one list of places, less the ones the
// dock already shows. On a wide screen nothing of it is there.
func TestOnAPhoneTheDockHoldsThePlacesAThumbReaches(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.run("a telephone", chromedp.EmulateViewport(390, 844, chromedp.EmulateMobile, chromedp.EmulateTouch),
		chromedp.Evaluate(`window.scrollTo(0, 0)`, nil))

	var dock struct {
		Labels []string `json:"labels"`
		Gap    float64  `json:"gap"`
		Small  []string `json:"small"`
		Burger bool     `json:"burger"`
	}

	p.evalJSON(`JSON.stringify((() => {
		const dock = document.querySelector('#dock');
		const parts = [...dock.children].filter((part) => part.getBoundingClientRect().width > 0);

		return {
			labels: parts.map((part) => part.innerText.trim().split('\n').pop()),
			gap: innerHeight - dock.getBoundingClientRect().bottom,
			small: parts.filter((part) => part.getBoundingClientRect().height < 44).map((part) => part.innerText.trim()),
			burger: document.querySelector('.topbar-row #nav-toggle') !== null,
		};
	})())`, &dock)

	if want := []string{"Start", "Week", "Stopwatch", "Calendar", "More"}; !slices.Equal(dock.Labels, want) {
		t.Errorf("the dock holds %v, want %v", dock.Labels, want)
	}

	if dock.Gap < 0 || dock.Gap > 40 {
		t.Errorf("the dock ends %.0fpx above the foot of the screen, want it at the foot", dock.Gap)
	}

	if len(dock.Small) > 0 || dock.Burger {
		t.Errorf("too small to press: %v; a burger left in the bar: %v", dock.Small, dock.Burger)
	}

	p.run("the week", p.click(`.dock-item[data-view="week"]`))
	p.waitShown("#view-week")

	if p.attr(`.dock-item[data-view="week"]`, "aria-current") != "true" {
		t.Error("the dock does not mark the week as the place on screen")
	}

	// The stopwatch: the first press leads to it, the next ones press its card's
	// own Start and Stop and book.
	p.run("the stopwatch", p.click("#dock-clock"))
	p.waitShown("#timer-start")

	if p.attr("#dock-clock", "aria-current") != "true" {
		t.Error("the dock does not mark the stopwatch as the place on screen")
	}

	p.run("start it from the dock", p.click("#dock-clock"))
	p.waitFor("the dock to show the running time", func() bool {
		var running bool

		p.run("read the dock's clock", chromedp.Evaluate(`document.querySelector('#dock-clock').classList.contains('running')
			&& /^0:00:\d\d$/.test(document.querySelector('#dock-clock-time').textContent)`, &running))

		return running
	})

	var stopped int

	p.run("stop it from the dock", chromedp.Evaluate(`(() => {
		window.stopPressed = 0;
		document.querySelector('#timer-stop').addEventListener('click', () => { window.stopPressed += 1; });
		document.querySelector('#dock-clock').click();
		return window.stopPressed;
	})()`, &stopped))

	if stopped != 1 {
		t.Errorf("a press on the running clock pressed Stop and book %d times, want once", stopped)
	}

	// More: every other place, above the dock and under the bar.
	p.run("open More", p.click("#nav-toggle"))

	var more struct {
		Places []string `json:"places"`
		Above  bool     `json:"above"`
	}

	p.evalJSON(`JSON.stringify((() => {
		const card = document.querySelector('#tabs').getBoundingClientRect();
		const dock = document.querySelector('#dock').getBoundingClientRect();
		const bar = document.querySelector('.topbar').getBoundingClientRect();

		return {
			places: [...document.querySelectorAll('#tabs > .tab')]
				.filter((tab) => tab.getBoundingClientRect().height > 0).map((tab) => tab.dataset.view),
			above: card.bottom <= dock.top && card.top >= bar.bottom - 1,
		};
	})())`, &more)

	// The places, apart from the account's own: those stand at the sheet's foot
	// with the account since 2026-12-03, its round in More's place.
	if want := []string{"overtime", "projects", "report"}; !slices.Equal(more.Places, want) || !more.Above {
		t.Errorf("More opens %v (between the bar and the dock: %v), want %v there", more.Places, more.Above, want)
	}

	p.run("choose the overtime", p.click(`.tab[data-view="overtime"]`))
	p.waitShown("#view-overtime")

	if !strings.Contains(p.attr("#nav-toggle", "class"), "current") || p.attr("#nav-toggle", "aria-expanded") != "false" {
		t.Errorf("after choosing a place behind More, More reads class %q and aria-expanded %q, want it marked and closed",
			p.attr("#nav-toggle", "class"), p.attr("#nav-toggle", "aria-expanded"))
	}

	var covered bool

	p.run("the end of the screen", chromedp.Evaluate(`(() => {
		window.scrollTo(0, document.documentElement.scrollHeight);
		const foot = document.querySelector('.site-footer').getBoundingClientRect();
		return foot.bottom > document.querySelector('#dock').getBoundingClientRect().top + 1;
	})()`, &covered))

	if covered {
		t.Error("the end of the screen stays under the dock")
	}

	var steps []string

	p.run("read the tour's steps", chromedp.Evaluate(`applicableTourSteps().map((step) => step.target)`, &steps))

	if !slices.Contains(steps, "#dock") || slices.Contains(steps, "#tabs") {
		t.Errorf("on a telephone the tour points at %v, want the dock and not the tabs it does not show", steps)
	}

	p.run("a laptop", chromedp.EmulateViewport(1280, 800))

	if p.visible("#dock") || !p.visible(`.tab[data-view="week"]`) {
		t.Error("on a wide screen the dock is shown, or the tabs are not")
	}
}

// A place whose dock button a role withholds while it keeps the tab stays behind
// More. The time entries are the case: an account that may read them and keeps
// no stopwatch has no clock in the dock, and with the tab left out behind More
// as well it would have no way to them at all.
func TestAPlaceTheDockCannotShowStaysBehindMore(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()

	var made bool

	p.awaitJSON(`(async () => {
		await api('/roles', { method: 'POST', body: JSON.stringify({
			name: 'reader', description: 'Reads their own time', permissions: ['timesheets:read:own'],
		}) });
		await api('/users', { method: 'POST', body: JSON.stringify({
			name: 'Rita Reader', email: 'rita@example.com', role: 'reader', password: 'rita-password-1',
		}) });
		return true;
	})()`, &made)

	p.run("sign out", pressSignOut(), chromedp.WaitVisible("#form-login", chromedp.ByID))
	p.signIn("rita@example.com", "rita-password-1")
	p.waitGone("#login-screen")
	p.settleWelcome()
	p.run("a telephone", chromedp.EmulateViewport(390, 844, chromedp.EmulateMobile, chromedp.EmulateTouch))

	if p.visible("#dock-clock") {
		t.Error("the dock offers a stopwatch to an account that may not keep one")
	}

	p.run("open More", p.click("#nav-toggle"))

	if !p.visible(`#tabs .tab[data-view="timesheets"]`) {
		t.Fatal("the time entries are neither in the dock nor behind More")
	}

	p.run("choose them", p.click(`#tabs .tab[data-view="timesheets"]`))
	p.waitShown("#view-timesheets")
}
