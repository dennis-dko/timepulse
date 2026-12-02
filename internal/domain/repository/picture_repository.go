package repository

import (
	"context"
	"time"

	"github.com/dennis-dko/timepulse/internal/domain/model"
)

// PictureRepository keeps the picture each account is shown by, one at most.
type PictureRepository interface {
	// ForUser returns somebody's picture, or a not-found error when they have
	// none.
	ForUser(ctx context.Context, userID uint) (*model.Picture, error)

	// ChangedAt reports when somebody's picture was last kept, and false when
	// they have none, without reading the picture itself: every page load asks.
	ChangedAt(ctx context.Context, userID uint) (time.Time, bool, error)

	// Replace stores somebody's picture in place of the one they had.
	Replace(ctx context.Context, picture *model.Picture) error

	// Delete removes somebody's picture, and reports whether there was one.
	Delete(ctx context.Context, userID uint) (bool, error)
}
