//go:build browser

package browser

import (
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
