package config_test

import (
	"testing"

	"github.com/dennis-dko/timepulse/internal/infrastructure/config"
)

// The served port is read the way GoFr reads HTTP_PORT, in its factory.go:
// whatever strconv.Atoi cannot read, and anything not positive, is 8000. Read any
// other way, a part asking where the application is served is told a port GoFr
// does not serve.
func TestTheServedPortIsReadTheWayGoFrReadsIt(t *testing.T) {
	for raw, want := range map[string]int{
		"":       8000,
		"8080":   8080,
		"0":      8000,
		"-1":     8000,
		"eighty": 8000,
		" 8080":  8000,
	} {
		if got := config.ServedPort(mapConfig{"HTTP_PORT": raw}); got != want {
			t.Errorf("HTTP_PORT=%q is served on %d, where GoFr serves %d", raw, got, want)
		}
	}
}
