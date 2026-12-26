package explorer

import (
	"errors"
	"testing"
)

func TestValidateExplorerPaths(t *testing.T) {
	for _, tc := range []struct {
		path       string
		doc, valid bool
	}{
		{"lojas", false, true}, {"lojas/sp", true, true}, {"lojas/sp/produtos", false, true},
		{"lojas/sp/produtos/p1", true, true}, {"lojas/sp", false, false},
		{"/lojas", false, false}, {"lojas//produtos", false, false}, {"lojas/..", true, false},
		{"lojas/  ", true, true}, {"projects/p/databases/d/documents/c", false, false},
	} {
		if got := ValidPath(tc.path, tc.doc); got != tc.valid {
			t.Errorf("caminho %q: %t", tc.path, got)
		}
	}
}

func TestRejectCursorFromAnotherSessionOrPath(t *testing.T) {
	documentCursor := makeCursor("documents", "1", "lojas", "sp")
	collectionCursor := makeCursor("collections", "1", "lojas/sp", "opaque")
	for _, tc := range []struct{ token, kind, id, path string }{
		{documentCursor, "documents", "2", "lojas"},
		{documentCursor, "documents", "1", "produtos"},
		{collectionCursor, "documents", "1", "lojas"},
		{collectionCursor, "collections", "1", "lojas/rj"},
	} {
		if _, err := readCursor(tc.token, tc.kind, tc.id, tc.path); !errors.Is(err, ErrCursor) {
			t.Fatalf("cursor aceito: %v", err)
		}
	}
}
