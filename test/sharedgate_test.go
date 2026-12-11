package test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// main hands the stopwatch's gates to the projects, so a project completed or
// deleted keeps out the bookings and the clocks that would land on it.
//
// The service tests wire the three services themselves, so a call taken out of
// main would leave every one of them green while the installation ran with the
// projects behind gates of their own: a booking could land on a project being
// completed, and a clock start on one being deleted - a clock nobody could
// stop. This is the one place that says main still makes the call.
func TestMainHandsTheProjectsTheStopwatchsGates(t *testing.T) {
	path := filepath.Join("..", "cmd", "main.go")

	file, err := parser.ParseFile(token.NewFileSet(), path, read(t, path), 0)
	if err != nil {
		t.Fatalf("parsing %s: %v", path, err)
	}

	calls := 0

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "WithGatesOf" {
			calls++
		}

		return true
	})

	if calls != 1 {
		t.Errorf("cmd/main.go calls WithGatesOf %d time(s), want once: the projects share the stopwatch's "+
			"gates and the time entries' behind it, or a project's completion and deletion stop keeping "+
			"out the bookings and clocks that would land on it", calls)
	}
}
