//go:build browser

package browser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// The appearance, the language and the way out are behind the account's name at
// every width.
//
// They are three controls beside an account's name, and the longest of them
// reads "Automatic (by time of day)" - wider than a telephone on their own, so
// on a narrow screen they wrapped into two further lines of a bar that is at
// the top of every screen and stays there. Measured on a 390px screen before
// they were folded away: the bar came to 190px, a quarter of the window, on a
// screen whose navigation had already been folded away for the same reason.
//
// What stays on the bar is the account's name - on a telephone its initials -
// because that is the one thing there that answers a question somebody has
// without pressing anything, and pressing it opens the three controls under it
// - on a telephone as on a wide screen. They used to share the navigation's drawer on a telephone; see
// TestOnAPhoneMoreAndTheNameOpenApartAndWhole for why they no longer do.
func TestTheAccountControlsAreBehindTheNameAtEveryWidth(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()

	folding := []string{"#theme-picker", "#language-picker", "#logout"}

	// Wide: behind the account's name, which opens them - since 2026-11-27, when
	// the bar became one line and three controls beside a name no longer fitted.
	p.run("a wide window", chromedp.EmulateViewport(1280, 900))

	for _, control := range folding {
		if p.visible(control) {
			t.Errorf("%s stands on the bar of a 1280px window rather than behind the account's name", control)
		}
	}

	p.run("open the account", p.click("#who"))

	for _, control := range folding {
		if !p.visible(control) {
			t.Errorf("%s is not behind the account's name on a 1280px window", control)
		}
	}

	p.run("close it again", chromedp.KeyEvent("\u001b"))

	if p.visible("#nav-toggle") {
		t.Error("a wide screen offers More for a bar that is already open")
	}

	// Narrow: folded away, and the bar is shorter for it.
	p.run("a telephone", chromedp.EmulateViewport(390, 760))

	for _, control := range folding {
		if p.visible(control) {
			t.Errorf("%s is still on the bar of a 390px screen, where it does not fit",
				control)
		}
	}

	if !p.visible("#who") {
		t.Error("the bar no longer says who is signed in")
	}

	// And the room it saves is the point of it, measured against the same bar
	// rather than against a number.
	//
	// This asked whether the bar came to less than a fifth of the window, which
	// is a bound on the wrong thing: how tall the bar is depends on how the
	// account's name wraps, and that depends on the fonts the machine has. It
	// held here at 109px and failed on the CI runner at 161, where "System
	// Administrator" takes two lines - a case that passes on the machine it was
	// written on and fails on the one that gates the release, over a difference
	// that is not about the change at all.
	//
	// So the controls are put back for a moment, by hand, and the bar measured
	// again. The difference between the two is exactly what folding them away
	// buys, on whatever machine is asking.
	folded := p.pixels(".topbar", "offsetHeight")

	// In the flow, as they stood on the bar: under the name they open over the
	// page, which takes no height from the bar either way.
	p.run("show them again for a moment", chromedp.Evaluate(
		`Object.assign(document.querySelector('#topbar-controls').style, {display: 'flex', position: 'static'})`, nil))

	shown := p.pixels(".topbar", "offsetHeight")

	// Against one of the controls rather than against a pixel count, which is
	// the same trap one step further in: the bar grew by 81px here, and a bound
	// of eighty would have been a second number that happened to hold on this
	// machine. What has to be true is that the bar loses a control's worth of
	// height - that they are folded away rather than merely quiet inside a bar
	// that stays as tall.
	picker := p.pixels("#theme-picker", "offsetHeight")

	p.run("and fold them back", chromedp.Evaluate(
		`document.querySelector('#topbar-controls').removeAttribute('style')`, nil))

	if shown-folded < picker {
		t.Errorf("folding them away saves %dpx, less than the %dpx the appearance "+
			"picker alone is tall: the bar is %dpx folded and %dpx with them on it",
			shown-folded, picker, folded, shown)
	}

	// Pressing the name brings them within reach.
	p.run("open the account", p.click("#who"))

	for _, control := range folding {
		if !p.visible(control) {
			t.Errorf("%s cannot be reached from the account's name on a telephone", control)
		}
	}

	// And opening it did not make the page draggable sideways, which is what the
	// navigation's own fold was about.
	var over float64

	p.evalJSON(`JSON.stringify(
		document.documentElement.scrollWidth - document.documentElement.clientWidth)`, &over)

	if over > 1 {
		t.Errorf("the open account is %.0fpx wider than the window", over)
	}

	// Each control says what it opens, and only that: a More that still named
	// the account's controls would tell a screen reader they are in the drawer.
	if names := p.attr("#who", "aria-controls"); names != "topbar-controls" {
		t.Errorf("the name's aria-controls is %q, want topbar-controls", names)
	}

	if names := strings.Fields(p.attr("#nav-toggle", "aria-controls")); len(names) != 1 || names[0] != "tabs" {
		t.Errorf("More's aria-controls is %q, want only tabs", names)
	}

	// Using one of them leaves the account open: three controls behind one press,
	// and a menu that shuts on the first of them makes the other two two more
	// presses each.
	p.run("choose dark", p.chooseOption("#theme-picker", "dark"))

	if p.attr("#who", "aria-expanded") != "true" {
		t.Error("choosing an appearance closed what the language is still in")
	}

	// The way out works from in there, which is the whole point of it being in
	// there.
	p.run("sign out", pressSignOut(),
		chromedp.WaitVisible("#form-login", chromedp.ByID))

	if !p.visible("#form-login") {
		t.Error("signing out from under the account's name did not reach the sign-in screen")
	}
}

// On a telephone More opens the places to go and nothing else, and the
// account's name opens the appearance, the language and the way out - apart, and
// each whole inside the window. Asked for by the maintainer on 2026-11-30.
//
// One drawer held both, the three controls at its foot under the places to go,
// and pressing the name opened the same drawer. An account that records time and
// administers has ten places to go, and at 360 by 640 the drawer was too short
// for them and the three controls together. The drawer is a nav, which wraps, so
// its column broke and the controls stood in a second column past the drawer's
// edge, cut off at "Automatisch (nach" and "Abmelde" - measured here, and what
// the maintainer saw on his telephone. Whatever the drawer holds now scrolls
// inside it rather than wrapping out of it.
func TestOnAPhoneMoreAndTheNameOpenApartAndWhole(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()

	// The account with the most places to go: one that records time and
	// administers, in German, whose words are the longest.
	p.createAccount(t, "bothe@example.com", "both-jobs-password-1", "user-admin")
	p.run("sign out", pressSignOut(),
		chromedp.WaitVisible("#form-login", chromedp.ByID))
	p.signIn("bothe@example.com", "both-jobs-password-1")
	p.waitGone("#login-screen")
	p.settleWelcome()
	p.chooseLanguage("de")

	controls := []string{"#theme-picker", "#language-picker", "#logout"}

	for _, size := range []struct{ w, h int64 }{{360, 640}, {390, 844}, {412, 780}} {
		at := fmt.Sprintf("%dx%d", size.w, size.h)

		p.run("a telephone of "+at,
			chromedp.EmulateViewport(size.w, size.h, chromedp.EmulateMobile, chromedp.EmulateTouch),
			chromedp.Evaluate(`window.scrollTo(0, 0)`, nil))

		p.run("open the menu", p.click("#nav-toggle"))

		for _, control := range controls {
			if p.visible(control) {
				t.Errorf("%s: %s is behind More, which is for the places to go", at, control)
			}
		}

		var cut []string

		p.evalJSON(`JSON.stringify((() => {
			const drawer = document.querySelector('#tabs');
			const box = drawer.getBoundingClientRect();

			return [...drawer.children]
				.filter((part) => {
					const r = part.getBoundingClientRect();

					return r.width > 0 && (r.left < box.left - 1 || r.right > box.right + 1);
				})
				.map((part) => part.id || part.textContent.trim());
		})())`, &cut)

		if len(cut) > 0 {
			t.Errorf("%s: the open drawer cuts off %v at its edge", at, cut)
		}

		p.run("open the account", p.click("#who"))

		if p.attr("#nav-toggle", "aria-expanded") != "false" {
			t.Errorf("%s: the drawer stayed open under the account's controls", at)
		}

		var whole []struct {
			Selector string `json:"selector"`
			Top      int    `json:"top"`
			Bottom   int    `json:"bottom"`
			Left     int    `json:"left"`
			Right    int    `json:"right"`
			Pressed  bool   `json:"pressed"`
		}

		p.evalJSON(fmt.Sprintf(`JSON.stringify(%s.map((selector) => {
			const control = document.querySelector(selector);
			const r = control.getBoundingClientRect();
			const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);

			return {
				selector,
				top: Math.round(r.top),
				bottom: Math.round(r.bottom),
				left: Math.round(r.left),
				right: Math.round(r.right),
				pressed: r.width > 0 && (hit === control || control.contains(hit)),
			};
		}))`, jsStrings(controls)), &whole)

		for _, c := range whole {
			if c.Top < 0 || c.Left < 0 || c.Bottom > int(size.h) || c.Right > int(size.w) || !c.Pressed {
				t.Errorf("%s: %s is not whole and pressable inside the window: %d..%d across, %d..%d down, pressed %v",
					at, c.Selector, c.Left, c.Right, c.Top, c.Bottom, c.Pressed)
			}
		}

		// And the other way round: More closes the account it opens over.
		p.run("open the menu again", p.click("#nav-toggle"))

		if p.attr("#who", "aria-expanded") != "false" || p.visible("#logout") {
			t.Errorf("%s: opening the drawer left the account's controls open", at)
		}

		p.run("close the menu", chromedp.KeyEvent("\u001b"))
	}
}

// The account is its initials in a circle, beside the title in the bar's first
// row on a telephone, and its name and role head the controls it opens - at
// every width.
//
// On a telephone the name and the role had a row of their own, because they did
// not fit beside the burger, the mark and the title: the bar was 125 pixels tall
// on every screen, where 65 hold everything. The maintainer chose the initials on
// 2026-12-01 from pictures of three ways to do it. A first name alone fitted at
// 390 pixels and broke the row again at 360, and a longer one would at any
// width; two letters fit whatever somebody is called. On a wide screen the name
// stayed written out until 2026-12-02, when the role in a German bar at 1,280
// pixels was cut to "Benu..." and the maintainer chose the round mark there too,
// with a picture of the account's own in place of the initials where there is
// one. The button still carries the whole name for a screen reader.
func TestTheAccountIsItsInitialsAndItsMenuNamesIt(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyAdmin()

	var status string

	p.run("create an account with a first and a last name", chromedp.Evaluate(`(async () => {
		const csrf = document.cookie.split(';').map(c => c.trim())
			.find(c => c.startsWith('timepulse_csrf='))?.slice('timepulse_csrf='.length) ?? '';
		const r = await fetch('/api/v1/users', {
			method: 'POST',
			credentials: 'same-origin',
			headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf },
			body: JSON.stringify({ name: 'Erika Mustermann', email: 'erika@example.com', role: 'user',
				password: 'a-long-enough-password' }),
		});
		return String(r.status);
	})()`, &status, awaitPromise))

	if status != "200" && status != "201" {
		t.Fatalf("could not create the account: HTTP %s", status)
	}

	p.run("sign out", pressSignOut(),
		chromedp.WaitVisible("#form-login", chromedp.ByID))
	p.signIn("erika@example.com", "a-long-enough-password")
	p.waitGone("#login-screen")
	p.settleWelcome()

	type account struct {
		Apart    float64 `json:"apart"`
		Width    float64 `json:"width"`
		Height   float64 `json:"height"`
		Right    float64 `json:"right"`
		Initials string  `json:"initials"`
		Drawn    string  `json:"drawn"`
		Said     string  `json:"said"`
	}

	read := func() account {
		var a account

		p.evalJSON(`JSON.stringify((() => {
			const box = (e) => e.getBoundingClientRect();
			const middle = (b) => (b.top + b.bottom) / 2;
			const who = document.querySelector('#who');

			return {
				apart: Math.abs(middle(box(who)) - middle(box(document.querySelector('#app-title')))),
				width: box(who).width,
				height: box(who).height,
				right: box(who).right,
				initials: who.dataset.initials ?? '',
				drawn: getComputedStyle(who, '::before').content,
				said: who.textContent,
			};
		})())`, &a)

		return a
	}

	drawsNothing := func(content string) bool { return content == "none" || content == "normal" }

	for _, width := range []int64{360, 390, 412} {
		at := fmt.Sprintf("%dpx", width)

		p.run("a telephone of "+at,
			chromedp.EmulateViewport(width, 780, chromedp.EmulateMobile, chromedp.EmulateTouch),
			chromedp.Evaluate(`window.scrollTo(0, 0)`, nil))

		a := read()

		if a.Initials != "EM" || drawsNothing(a.Drawn) {
			t.Errorf("%s: the account's initials are %q and the bar draws %s, want EM drawn", at, a.Initials, a.Drawn)
		}

		if a.Apart > 4 {
			t.Errorf("%s: the account stands %.0fpx off the title's line, on a row of its own", at, a.Apart)
		}

		if a.Width < 44 || a.Width-a.Height > 1 || a.Height-a.Width > 1 || a.Right > float64(width) {
			t.Errorf("%s: the account is %.0f by %.0f pixels and ends at %.0f, want a circle a finger can press inside the window",
				at, a.Width, a.Height, a.Right)
		}

		if !strings.Contains(a.Said, "Erika Mustermann") {
			t.Errorf("%s: the button says %q, and no longer carries the name for a screen reader", at, a.Said)
		}

		p.run("open the account", p.click("#who"))

		var head struct {
			Text  string `json:"text"`
			Shown bool   `json:"shown"`
			Above bool   `json:"above"`
		}

		p.evalJSON(`JSON.stringify((() => {
			const head = document.querySelector('#account-head');
			if (!head) return { text: '', shown: false, above: false };

			const b = head.getBoundingClientRect();

			return {
				text: head.innerText,
				shown: b.height > 0,
				above: b.bottom <= document.querySelector('#theme-picker').getBoundingClientRect().top,
			};
		})())`, &head)

		if !head.Shown || !head.Above || !strings.Contains(head.Text, "Erika Mustermann") || !strings.Contains(head.Text, "User") {
			t.Errorf("%s: the open account says %q above its controls (shown %v, above them %v), want the name and the role",
				at, head.Text, head.Shown, head.Above)
		}

		p.run("close the account", chromedp.KeyEvent("\u001b"))
	}

	p.run("a laptop", chromedp.EmulateViewport(1280, 800))

	if a := read(); a.Initials != "EM" || drawsNothing(a.Drawn) || a.Width < 44 ||
		a.Width-a.Height > 1 || a.Height-a.Width > 1 {
		t.Errorf("1280px: the account is %.0f by %.0f pixels and the bar draws %s, want EM in a circle",
			a.Width, a.Height, a.Drawn)
	}

	p.run("open the account", p.click("#who"))

	if head := p.text("#account-head"); !p.visible("#account-head") ||
		!strings.Contains(head, "Erika Mustermann") || !strings.Contains(head, "User") {
		t.Errorf("1280px: the open account says %q, want the name and the role", head)
	}
}

// jsStrings writes a list of strings as a script's array literal.
func jsStrings(list []string) string {
	quoted := make([]string, len(list))

	for i, s := range list {
		quoted[i] = fmt.Sprintf("%q", s)
	}

	return "[" + strings.Join(quoted, ", ") + "]"
}

// The open menu fits in the window and scrolls inside itself.
//
// On a telephone held sideways the menu holds more than the window does. When
// it unfolded inside the bar, the open bar was 601 pixels tall in 390, and the
// points at the bottom of the list lay below its edge: scrolling reached them
// only after the whole page had passed underneath, 1,382 pixels with nothing on
// screen moving, which is a menu that looks as if it ends at the edge. The
// drawer it opens as now ends at the window's edge, and what does not fit
// scrolls inside it.
func TestTheOpenMenuFitsTheWindowAndScrollsInIt(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()

	for _, size := range []struct{ w, h int64 }{{844, 390}, {568, 320}} {
		p.run(fmt.Sprintf("a %dx%d telephone held sideways", size.w, size.h),
			chromedp.EmulateViewport(size.w, size.h),
			chromedp.Evaluate(`window.scrollTo(0, 0)`, nil))

		p.run("open the menu", p.click("#nav-toggle"))

		var reading struct {
			Bottom  float64 `json:"bottom"`
			Window  float64 `json:"window"`
			Last    string  `json:"last"`
			Reached bool    `json:"reached"`
		}

		p.evalJSON(`JSON.stringify((() => {
			const drawer = document.querySelector('#tabs');
			const last = [...drawer.querySelectorAll('.tab')].filter((tab) => !tab.hidden).pop();

			// Scrolled the way a finger on the menu scrolls it: the drawer, not the page.
			drawer.scrollTop = drawer.scrollHeight;

			const r = last.getBoundingClientRect();
			const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);

			return {
				bottom: drawer.getBoundingClientRect().bottom,
				window: window.innerHeight,
				last: last.textContent.trim(),
				reached: r.bottom <= window.innerHeight && (hit === last || last.contains(hit)),
			};
		})())`, &reading)

		if reading.Bottom > reading.Window+1 {
			t.Errorf("at %dx%d the open menu ends at %.0fpx in a %.0fpx window", size.w, size.h, reading.Bottom, reading.Window)
		}

		if !reading.Reached {
			t.Errorf("at %dx%d the menu's last point, %q, cannot be scrolled into view inside the open menu",
				size.w, size.h, reading.Last)
		}

		p.run("close the menu", p.click("#nav-toggle"))
	}
}

// The open menu is a card standing on the dock, holding the places the dock does
// not, with the rest of the screen dimmed above it, and a press there closes it.
// It was a drawer at the left under the bar while a burger at the top opened it,
// asked for by the maintainer on 2026-11-27; since 2026-12-01 More in the dock
// opens it, from where the thumb already is. Before either, the menu unfolded
// the bar itself to the height of the window, so on a telephone it covered the
// screen and there was nowhere beside it to press.
func TestTheOpenMenuIsACardThatAPressBesideCloses(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.readyWorker()
	p.run("a telephone", chromedp.EmulateViewport(390, 844))
	p.run("open the menu", p.click("#nav-toggle"))

	var card struct {
		Top       float64 `json:"top"`
		Bottom    float64 `json:"bottom"`
		Width     float64 `json:"width"`
		BarBottom float64 `json:"barBottom"`
		DockTop   float64 `json:"dockTop"`
	}

	p.evalJSON(`JSON.stringify((() => {
		const box = document.querySelector('#tabs').getBoundingClientRect();

		return {
			top: box.top,
			bottom: box.bottom,
			width: window.innerWidth,
			barBottom: document.querySelector('header.topbar .topbar-row').getBoundingClientRect().bottom,
			dockTop: document.querySelector('#dock').getBoundingClientRect().top,
		};
	})())`, &card)

	if card.Top < card.BarBottom-1 || card.Bottom > card.DockTop+1 {
		t.Errorf("the open menu runs from %.0f to %.0f, want it between the bar (%.0f) and the dock (%.0f)",
			card.Top, card.Bottom, card.BarBottom, card.DockTop)
	}

	if card.Top-card.BarBottom < 48 {
		t.Errorf("the open menu leaves %.0fpx above it to press", card.Top-card.BarBottom)
	}

	p.run("press above it", chromedp.MouseClickXY(card.Width/2, card.BarBottom+24))

	if p.attr("#nav-toggle", "aria-expanded") != "false" {
		t.Error("a press beside the open menu left it open")
	}
}
