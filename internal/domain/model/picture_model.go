package model

import "time"

// Picture is the picture an account chose to be shown by, as the copy the
// interface draws: the part its owner picked, scaled to fit PictureSize and
// written out again as a PNG data URI. The photograph it came from is never
// kept, and with it goes whatever its camera wrote into the file - a place
// among it.
//
// One per account at most. A new one replaces the one before.
type Picture struct {
	UserID    uint
	Image     string
	UpdatedAt time.Time
}

// PictureSize is the longest side of the copy kept, in pixels: room for the
// round 44 pixels the bar draws it at on a screen of three device pixels to
// one, and for the larger preview on My account.
const PictureSize = 192
