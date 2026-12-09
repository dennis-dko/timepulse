package test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

// The page asks for a document's rows a page at a time and stops at
// ROWS_IN_A_DOCUMENT, which has to be the most rows the server's document
// handler lays out. Below it, the log and the entries leave as fewer rows than
// a document has room for and say they were cut short; above it, the server
// refuses the document as too long. The page kept the number twice, under two
// names, and compared neither with the server's.
func TestTheRowsThePageAsksForAreTheRowsADocumentHolds(t *testing.T) {
	path := filepath.Join("..", "internal", "interface", "api", "v1", "rest", "document_handler.go")

	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("parse the document handler: %v", err)
	}

	server := ""

	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}

		for i, name := range spec.Names {
			if name.Name == "maxRows" && i < len(spec.Values) {
				if literal, ok := spec.Values[i].(*ast.BasicLit); ok {
					server = literal.Value
				}
			}
		}

		return true
	})

	if _, err := strconv.Atoi(server); err != nil {
		t.Fatalf("the document handler no longer declares maxRows as a number (%q), so this test compares nothing", server)
	}

	js, err := os.ReadFile(filepath.Join("..", "internal", "interface", "web", "asset", "app.js"))
	if err != nil {
		t.Fatalf("read app.js: %v", err)
	}

	match := regexp.MustCompile(`(?m)^const ROWS_IN_A_DOCUMENT = (\d+);`).FindSubmatch(js)
	if match == nil {
		t.Fatal("app.js no longer declares ROWS_IN_A_DOCUMENT, so this test compares nothing")
	}

	if string(match[1]) != server {
		t.Errorf("the page asks for %s rows and a document holds %s", match[1], server)
	}
}
