//go:build browser

package browser

import (
	"context"
	"testing"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// fadesWatched starts a record of whether the dock is ever faded, and whether it
// then took no presses, so that a fade lasting a moment is seen as well as one
// that stays.
const fadesWatched = `(() => {
	const dock = document.querySelector('#dock');
	window.dockFaded = false;
	window.dockPressable = true;

	new MutationObserver(() => {
		if (!dock.classList.contains('faded')) return;
		window.dockFaded = true;
		window.dockPressable = getComputedStyle(dock).pointerEvents !== 'none';
	}).observe(dock, { attributes: true, attributeFilter: ['class'] });
})()`

// fingerDrawn draws a finger along the left edge of the page from y by dy - up for
// a negative dy, which scrolls the page down - in eight steps, as touches the
// browser itself takes: what CDP's synthesized touch gesture sends a headless
// Chrome stops at the first touch and scrolls nothing, measured.
func fingerDrawn(y, dy float64) chromedp.Action {
	return chromedp.ActionFunc(func(ctx context.Context) error {
		if err := input.DispatchTouchEvent(input.TouchStart, []*input.TouchPoint{{X: 8, Y: y}}).Do(ctx); err != nil {
			return err
		}

		for step := 1; step <= 8; step++ {
			at := []*input.TouchPoint{{X: 8, Y: y + dy*float64(step)/8}}

			if err := input.DispatchTouchEvent(input.TouchMove, at).Do(ctx); err != nil {
				return err
			}
		}

		return input.DispatchTouchEvent(input.TouchEnd, []*input.TouchPoint{}).Do(ctx)
	})
}

// On a telephone the dock fades out while somebody scrolls the page and comes
// back once it rests, and while it is gone a press goes to the page under it.
//
// Asked for by the maintainer on 2026-12-03, for the telephone and the app, so
// that what is being scrolled to is not read through the dock. Only a scroll
// somebody started: the page scrolls itself whenever a dock press opens a screen
// at its top, and a dock that faded for that went out under the finger that had
// pressed it. And not for somebody whose system asks for less motion: a dock
// coming and going with every scroll is the motion they asked to be spared.
func TestOnAPhoneTheDockFadesWhileThePageScrollsAndComesBackAtRest(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.run("a telephone", chromedp.EmulateViewport(390, 844, chromedp.EmulateMobile, chromedp.EmulateTouch))
	p.readyWorker()

	var room float64

	p.evalJSON(`JSON.stringify(document.documentElement.scrollHeight - window.innerHeight)`, &room)

	if room < 400 {
		t.Fatalf("the greeting is only %.0fpx taller than the window; this case needs a page to scroll", room)
	}

	var watched struct {
		Faded     bool `json:"faded"`
		Pressable bool `json:"pressable"`
	}

	read := `(async () => {
		await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
		return { faded: window.dockFaded, pressable: window.dockPressable };
	})()`

	// The page scrolling itself, as a press on the dock makes it.
	p.run("watch the dock", chromedp.Evaluate(fadesWatched, nil))
	p.run("the page scrolls itself", chromedp.Evaluate(`window.scrollTo(0, 300)`, nil))
	p.awaitJSON(read, &watched)

	if watched.Faded {
		t.Error("the dock faded when the page scrolled itself, as it does under a press on the dock")
	}

	// A space typed into a field moves the caret, not the page, so the page
	// scrolling itself just after it is still not somebody scrolling.
	p.run("type a space into a field", chromedp.Evaluate(`(() => {
		const field = document.createElement('input');
		document.querySelector('section.view:not([hidden])').prepend(field);
		field.focus();
	})()`, nil), chromedp.KeyEvent(" "))
	p.run("watch the dock after typing", chromedp.Evaluate(fadesWatched, nil))
	p.run("the page scrolls itself after the space", chromedp.Evaluate(`window.scrollTo(0, 80)`, nil))
	p.awaitJSON(read, &watched)

	if watched.Faded {
		t.Error("the dock faded when the page scrolled itself after a space was typed into a field")
	}

	// A finger drawn up the page.
	p.run("watch the dock again", chromedp.Evaluate(fadesWatched, nil))
	p.run("a finger scrolls", fingerDrawn(600, -240))
	p.awaitJSON(read, &watched)

	if !watched.Faded || watched.Pressable {
		t.Errorf("while a finger scrolled the page the dock faded %v and took presses %v; want it faded and out of the way",
			watched.Faded, watched.Pressable)
	}

	p.waitEvaluates("the dock back once the page rests",
		`String(!document.querySelector('#dock').classList.contains('faded'))`, "true")
	p.waitEvaluates("the dock drawn in full again", `getComputedStyle(document.querySelector('#dock')).opacity`, "1")

	// Somebody who asked their system for less motion keeps the dock where it is.
	p.run("ask for less motion", emulation.SetEmulatedMedia().WithFeatures([]*emulation.MediaFeature{
		{Name: "prefers-reduced-motion", Value: "reduce"},
	}))
	p.run("watch the dock once more", chromedp.Evaluate(fadesWatched, nil))
	p.run("a finger scrolls again", fingerDrawn(300, 240))
	p.awaitJSON(read, &watched)

	if watched.Faded {
		t.Error("the dock faded for somebody who asked for less motion")
	}
}
