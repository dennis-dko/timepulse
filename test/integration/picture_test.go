//go:build integration

package integration

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
)

// pictureOf is a PNG of the given size as a data URI, a gradient so that it
// compresses as a photograph does rather than to nothing.
func pictureOf(t *testing.T, width, height int) string {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := range height {
		for x := range width {
			img.Set(x, y, color.RGBA{R: uint8(x * 255 / width), G: uint8(y * 255 / height), B: 120, A: 255})
		}
	}

	var out bytes.Buffer

	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes())
}

// sizeOf decodes a picture data URI and answers its size.
func sizeOf(t *testing.T, dataURI string) image.Point {
	t.Helper()

	_, encoded, found := strings.Cut(dataURI, ",")
	if !found || !strings.HasPrefix(dataURI, "data:image/png;base64,") {
		t.Fatalf("the kept picture is not a PNG data URI: %.60s", dataURI)
	}

	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}

	config, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}

	return image.Point{X: config.Width, Y: config.Height}
}

type pictureOnTheWire struct {
	Image   string `json:"image"`
	Version int64  `json:"version"`
}

// A picture is kept as the copy the bar draws, never as the file it came from.
//
// The maintainer asked on 2026-12-02 for the account's name on the bar to give
// way to a picture of the account's own choosing. What is kept is the part its
// owner chose, scaled to fit 192 pixels and written out again: a photograph that
// arrives with its camera's notes in it - a place among them - is not stored.
// /me says which picture is in force, and taking it away leaves the initials.
func TestAPictureIsKeptAsTheCopyTheBarDraws(t *testing.T) {
	t.Parallel()

	_, _, worker := startWithWorker(t)

	var kept pictureOnTheWire

	worker.must(worker.api(http.MethodPut, "/me/picture", map[string]any{
		"image": pictureOf(t, 800, 600),
		"crop":  map[string]any{"x": 0.125, "y": 0, "w": 0.75, "h": 1},
	}), http.StatusOK).Data(t, &kept)

	if got := sizeOf(t, kept.Image); got.X != 192 || got.Y != 192 {
		t.Errorf("the kept picture is %dx%d, want the chosen square scaled to 192x192", got.X, got.Y)
	}

	var me struct {
		PictureVersion int64 `json:"pictureVersion"`
	}

	worker.must(worker.api(http.MethodGet, "/me", nil), http.StatusOK).Data(t, &me)

	if me.PictureVersion == 0 || me.PictureVersion != kept.Version {
		t.Errorf("/me reports picture %d, want the one kept, %d", me.PictureVersion, kept.Version)
	}

	var read pictureOnTheWire

	worker.must(worker.api(http.MethodGet, "/me/picture", nil), http.StatusOK).Data(t, &read)

	if read.Image != kept.Image {
		t.Error("the picture read back is not the one kept")
	}

	worker.must(worker.api(http.MethodDelete, "/me/picture", nil), http.StatusOK, http.StatusNoContent)

	if r := worker.api(http.MethodGet, "/me/picture", nil); r.Status != http.StatusNotFound {
		t.Errorf("a picture taken away answered %d, want 404", r.Status)
	}

	worker.must(worker.api(http.MethodGet, "/me", nil), http.StatusOK).Data(t, &me)

	if me.PictureVersion != 0 {
		t.Errorf("/me reports picture %d after it was taken away, want none", me.PictureVersion)
	}
}

// A picture is held to what a logo is held to: a PNG or a JPEG, of a bounded
// size, and of no more pixels than the scaler will take - because it is decoded
// on the server, from bytes somebody chose.
func TestAPictureIsHeldToWhatALogoIsHeldTo(t *testing.T) {
	t.Parallel()

	_, _, worker := startWithWorker(t)

	for _, tc := range []struct {
		name  string
		image string
		code  string
	}{
		{"a drawing", "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte("<svg/>")), "pictureNotRaster"},
		{"not an image at all", "a picture", "pictureNotRaster"},
		{"a file past the bound", "data:image/png;base64," + strings.Repeat("A", 1<<20), "pictureTooLarge"},
	} {
		r := worker.api(http.MethodPut, "/me/picture", map[string]any{"image": tc.image})

		if r.Status < 400 || codeOf(r) != tc.code {
			t.Errorf("%s was answered %d %s, want %s", tc.name, r.Status, codeOf(r), tc.code)
		}
	}
}

// An account's picture goes with the account, and is in what its owner is
// handed of it.
func TestAPictureGoesWithItsAccountAndIsInItsExport(t *testing.T) {
	t.Parallel()

	a, admin, worker := startWithWorker(t)

	worker.must(worker.api(http.MethodPut, "/me/picture", map[string]any{"image": pictureOf(t, 300, 300)}), http.StatusOK)

	exported := worker.api(http.MethodGet, "/me/export", nil)

	archive, err := zip.NewReader(bytes.NewReader(exported.Body), int64(len(exported.Body)))
	if err != nil {
		t.Fatalf("the export is not a ZIP: %v", err)
	}

	var picture []map[string]any

	for _, file := range archive.File {
		if file.Name != "picture.json" {
			continue
		}

		opened, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}

		content, _ := io.ReadAll(opened)
		_ = opened.Close()

		if err := json.Unmarshal(content, &picture); err != nil {
			t.Fatalf("picture.json is not a list of rows: %v", err)
		}
	}

	if len(picture) != 1 || !strings.HasPrefix(picture[0]["image"].(string), "data:image/png;base64,") {
		t.Errorf("the export holds %d picture rows, want the one kept as it is drawn", len(picture))
	}

	var me struct {
		User userResponse `json:"user"`
	}

	worker.must(worker.api(http.MethodGet, "/me", nil), http.StatusOK).Data(t, &me)
	admin.must(admin.api(http.MethodDelete, path("/users/", me.User.ID), nil), http.StatusOK, http.StatusNoContent)

	if left := a.Rows(t, "user_pictures", "user_id = ?", me.User.ID); left != 0 {
		t.Errorf("%d picture(s) outlived the account they belonged to", left)
	}
}
