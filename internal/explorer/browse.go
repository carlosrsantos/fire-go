package explorer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

const pageSize = 50
const maxCursorSize = 64 * 1024

var ErrPath = errors.New("caminho inválido")
var ErrCursor = errors.New("cursor inválido")

type Item struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type Page struct {
	Items  []Item `json:"items"`
	Cursor string `json:"cursor"`
}

type cursor struct {
	Kind    string
	Session string
	Path    string
	After   string
}

func validID(id string) bool {
	return id != "" && id != "." && id != ".." && len(id) <= 1500 && utf8.ValidString(id) && !strings.ContainsAny(id, "/\x00")
}

func ValidPath(path string, wantDocument bool) bool {
	if path == "" || len(path) > 6144 {
		return false
	}
	parts := strings.Split(path, "/")
	if (len(parts)%2 == 0) != wantDocument {
		return false
	}
	for _, part := range parts {
		if !validID(part) {
			return false
		}
	}
	// Caminhos absolutos do SDK devem ser rejeitados mesmo sem barra inicial.
	return !(len(parts) >= 5 && parts[0] == "projects" && parts[2] == "databases" && parts[4] == "documents")
}

func readCursor(value, kind, session, path string) (string, error) {
	if value == "" {
		return "", nil
	}
	if len(value) > maxCursorSize {
		return "", ErrCursor
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return "", ErrCursor
	}
	var c cursor
	if err = json.Unmarshal(raw, &c); err != nil || c.Kind != kind || c.Session != session || c.Path != path || c.After == "" {
		return "", ErrCursor
	}
	return c.After, nil
}

func makeCursor(kind, session, path, after string) string {
	if after == "" {
		return ""
	}
	raw, _ := json.Marshal(cursor{Kind: kind, Session: session, Path: path, After: after})
	return base64.RawURLEncoding.EncodeToString(raw)
}

func ListCollections(ctx context.Context, client *firestore.Client, session, parent, token string) (Page, int, error) {
	if parent != "" && !ValidPath(parent, true) {
		return Page{}, 0, ErrPath
	}
	after, err := readCursor(token, "collections", session, parent)
	if err != nil {
		return Page{}, 0, err
	}
	var collections *firestore.CollectionIterator
	if parent == "" {
		collections = client.Collections(ctx)
	} else {
		collections = client.Doc(parent).Collections(ctx)
	}
	var refs []*firestore.CollectionRef
	next, err := iterator.NewPager(collections, pageSize, after).NextPage(&refs)
	if err != nil && !errors.Is(err, iterator.Done) {
		return Page{}, 0, err
	}
	items := make([]Item, 0, len(refs))
	for _, ref := range refs {
		path := ref.ID
		if parent != "" {
			path = parent + "/" + path
		}
		items = append(items, Item{ID: ref.ID, Path: path})
	}
	return Page{Items: items, Cursor: makeCursor("collections", session, parent, next)}, 1, nil
}

func ListDocuments(ctx context.Context, client *firestore.Client, session, path, token string) (Page, int, error) {
	if !ValidPath(path, false) {
		return Page{}, 0, ErrPath
	}
	after, err := readCursor(token, "documents", session, path)
	if err != nil {
		return Page{}, 0, err
	}
	if after != "" && !validID(after) {
		return Page{}, 0, ErrCursor
	}
	query := client.Collection(path).Select().OrderBy(firestore.DocumentID, firestore.Asc).Limit(pageSize)
	if after != "" {
		query = query.StartAfter(after)
	}
	page, reads, last, err := readDocumentPage(ctx, query, path)
	if err == nil && len(page.Items) == pageSize {
		page.Cursor = makeCursor("documents", session, path, last.Ref.ID)
	}
	return page, reads, err
}

func readDocumentPage(ctx context.Context, query firestore.Query, path string) (Page, int, *firestore.DocumentSnapshot, error) {
	it := query.Documents(ctx)
	defer it.Stop()
	page := Page{Items: make([]Item, 0, pageSize)}
	var last *firestore.DocumentSnapshot
	for {
		doc, err := it.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return Page{}, len(page.Items), nil, err
		}
		page.Items = append(page.Items, Item{ID: doc.Ref.ID, Path: path + "/" + doc.Ref.ID})
		last = doc
	}
	return page, max(1, len(page.Items)), last, nil
}
