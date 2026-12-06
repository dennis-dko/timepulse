//go:build browser

package browser

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/chromedp/chromedp"
)

// aPictureFile writes a PNG of a photograph's shape to a file a case can choose.
func aPictureFile(t *testing.T) string {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 600, 400))

	for y := range 400 {
		for x := range 600 {
			img.Set(x, y, color.RGBA{R: uint8(x * 255 / 600), G: uint8(y * 255 / 400), B: 160, A: 255})
		}
	}

	path := filepath.Join(t.TempDir(), "me.png")

	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = file.Close() }()

	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}

	return path
}

// TestAPictureChosenOnMyAccountStandsOnTheBar walks the picture the maintainer
// asked for on 2026-12-02: chosen on My account as a logo is - a file, then the
// part of it to show - it stands on the bar in place of the initials, is there
// again after a reload, and once removed the initials are back.
func TestAPictureChosenOnMyAccountStandsOnTheBar(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.run("a laptop", chromedp.EmulateViewport(1280, 900))
	p.readyWorker()
	p.chooseLanguage("de")

	var title string

	p.evalJSON(`JSON.stringify(t('crop.pictureTitle', ''))`, &title)

	p.run("open my account", chromedp.Evaluate(`switchView('settings')`, nil))
	p.showTabOf("#picture-card")
	p.run("choose a picture", chromedp.SetUploadFiles("#picture-file", []string{aPictureFile(t)}, chromedp.ByQuery))
	p.waitShown("#crop-overlay")
	p.waitForText("#crop-title", title)
	p.run("use the part chosen", p.click("#crop-apply"))

	onTheBar := func() bool {
		var drawn bool

		p.run("look at the bar", chromedp.Evaluate(`(() => {
			const picture = document.querySelector('#who img.who-picture');
			return Boolean(picture && picture.complete && picture.naturalWidth > 0);
		})()`, &drawn))

		return drawn
	}

	p.waitFor("the picture on the bar", onTheBar)
	p.waitShown("#picture-preview img")
	p.waitShown("#picture-remove")

	p.reload()
	p.waitFor("the picture on the bar after a reload", onTheBar)

	p.run("open my account", chromedp.Evaluate(`switchView('settings')`, nil))
	p.showTabOf("#picture-card")
	p.run("remove the picture", p.click("#picture-remove"))
	p.waitFor("the initials back on the bar", func() bool { return !onTheBar() })

	var initials string

	p.run("read the initials", chromedp.Evaluate(`getComputedStyle(document.querySelector('#who'), '::before').content`, &initials))

	if initials == "none" || initials == "normal" || initials == "" {
		t.Errorf("with the picture removed the bar draws %s, want the initials", initials)
	}
}

// pictureCrop is a part of a picture as the page and the API both write it.
type pictureCrop struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// near reports whether two parts are the same to the four places the server
// keeps a part to.
func (c pictureCrop) near(other pictureCrop) bool {
	same := func(a, b float64) bool { return a-b < 0.001 && b-a < 0.001 }

	return same(c.X, other.X) && same(c.Y, other.Y) && same(c.W, other.W) && same(c.H, other.H)
}

// TestAnotherPartOfThePictureIsChosenByPressingIt walks the options the
// maintainer asked for on 2026-12-06, the logo's: the preview of the picture is
// pressed to choose another part of it, the chooser opens on the part chosen
// before - after a reload as well - and the second choice sends the part alone,
// because the picture it is cut from is kept on the server.
func TestAnotherPartOfThePictureIsChosenByPressingIt(t *testing.T) {
	t.Parallel()

	p := open(t)
	p.run("a laptop", chromedp.EmulateViewport(1280, 900))
	p.readyWorker()

	p.run("open my account", chromedp.Evaluate(`switchView('settings')`, nil))
	p.showTabOf("#picture-card")

	// Nothing to choose a part of yet: the preview holds the initials and cannot
	// be pressed, and the sentence saying it can is not there.
	var before struct {
		Pressable bool `json:"pressable"`
		Hint      bool `json:"hint"`
	}

	p.evalJSON(`JSON.stringify({
		pressable: !document.querySelector('#picture-recrop').disabled,
		hint: !document.querySelector('#picture-crop-hint').hidden,
	})`, &before)

	if before.Pressable || before.Hint {
		t.Errorf("with no picture the preview can be pressed: %v, and says so: %v - want neither",
			before.Pressable, before.Hint)
	}

	first := pictureCrop{X: 0, Y: 0, W: 0.5, H: 0.75}

	p.run("choose a picture", chromedp.SetUploadFiles("#picture-file", []string{aPictureFile(t)}, chromedp.ByQuery))
	p.waitShown("#crop-overlay")
	p.run("take the top left", chromedp.Evaluate(`(() => {
		cropBox = { x: 0, y: 0, w: 0.5, h: 0.75 };
		drawCropBox();
		document.querySelector('#crop-apply').click();
		return 1;
	})()`, nil))
	p.waitShown("#picture-preview img")
	p.waitShown("#picture-crop-hint")

	// What the chooser opens on, read once it has placed a selection of its own:
	// the box is set beforehand to one it cannot have chosen, so the wait cannot
	// end on what the last choice left behind.
	openedOn := func(what string) pictureCrop {
		p.t.Helper()

		p.run("forget the last selection", chromedp.Evaluate(`(() => {
			cropBox = { x: 0.9, y: 0.9, w: 0.01, h: 0.01 };
			return 1;
		})()`, nil))
		p.run(what, p.click("#picture-recrop"))
		p.waitShown("#crop-overlay")

		var opened pictureCrop

		p.waitFor("the chooser to place its selection", func() bool {
			p.evalJSON(`JSON.stringify(cropBox)`, &opened)

			return opened.W != 0.01
		})

		return opened
	}

	if opened := openedOn("press the preview"); !opened.near(first) {
		t.Errorf("pressing the preview opened the chooser on %+v, want the part chosen, %+v", opened, first)
	}

	// The second choice, watched as it goes: the body it sends is the one thing
	// neither side's log shows.
	p.run("watch the save", chromedp.Evaluate(`(() => {
		window.__sent = [];
		const real = window.fetch;

		window.fetch = (url, options) => {
			if (String(url).endsWith('/me/picture') && options?.method === 'PUT') {
				window.__sent.push(String(options.body));
			}

			return real(url, options);
		};

		return 1;
	})()`, nil))

	second := pictureCrop{X: 0.5, Y: 0.25, W: 0.5, H: 0.75}

	p.run("take the bottom right", chromedp.Evaluate(`(() => {
		cropBox = { x: 0.5, y: 0.25, w: 0.5, h: 0.75 };
		drawCropBox();
		document.querySelector('#crop-apply').click();
		return 1;
	})()`, nil))

	var sent []string

	p.waitFor("the second part to be sent", func() bool {
		p.evalJSON(`JSON.stringify(window.__sent)`, &sent)

		return len(sent) > 0
	})

	var body struct {
		Image *string     `json:"image"`
		Crop  pictureCrop `json:"crop"`
	}

	if err := json.Unmarshal([]byte(sent[0]), &body); err != nil {
		t.Fatalf("the second choice sent %.80q: %v", sent[0], err)
	}

	if body.Image != nil {
		t.Errorf("the second choice sent the picture again, %d characters of it, where the part alone will do",
			len(*body.Image))
	}

	if !body.Crop.near(second) {
		t.Errorf("the second choice sent the part %+v, want %+v", body.Crop, second)
	}

	var kept struct {
		Crop *pictureCrop `json:"crop"`
	}

	p.waitFor("the server to keep the second part", func() bool {
		p.awaitJSON(`api('/me/picture/source')`, &kept)

		return kept.Crop != nil && kept.Crop.near(second)
	})

	p.reload()
	p.run("open my account again", chromedp.Evaluate(`switchView('settings')`, nil))
	p.showTabOf("#picture-card")
	p.waitShown("#picture-preview img")

	if opened := openedOn("press the preview after a reload"); !opened.near(second) {
		t.Errorf("after a reload the chooser opened on %+v, want the part kept, %+v", opened, second)
	}
}
