package explorer

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"cloud.google.com/go/firestore"
	"github.com/carlosrsantos/fire-go/internal/codec"
)

var ErrQuery = errors.New("consulta inválida")

type QueryOptions struct {
	FilterField string `json:"filterField"`
	Operator    string `json:"operator"`
	Value       string `json:"value"`
	SortField   string `json:"sortField"`
	Descending  bool   `json:"descending"`
}

type queryCursor struct {
	Scope [32]byte
	ID    string
	Value string
}

// fieldPath interpreta pontos como separadores de campos aninhados.
func fieldPath(field string) (firestore.FieldPath, error) {
	if field == "" {
		return nil, nil
	}
	if len(field) > 1500 || !utf8.ValidString(field) {
		return nil, ErrQuery
	}
	parts := strings.Split(field, ".")
	for _, part := range parts {
		if part == "" || part == firestore.DocumentID || strings.ContainsRune(part, 0) {
			return nil, ErrQuery
		}
	}
	return firestore.FieldPath(parts), nil
}

func DocumentPath(collection, id string) (string, error) {
	path := collection + "/" + id
	if !validID(id) || !ValidPath(collection, false) || !ValidPath(path, true) {
		return "", ErrPath
	}
	return path, nil
}

func documentResolver(client *firestore.Client) func(string) *firestore.DocumentRef {
	return func(path string) *firestore.DocumentRef {
		if !ValidPath(path, true) {
			return nil
		}
		return client.Doc(path)
	}
}

func QueryDocuments(ctx context.Context, client *firestore.Client, session, path, project, database, token string, options QueryOptions) (Page, int, error) {
	if !ValidPath(path, false) {
		return Page{}, 0, ErrPath
	}
	filter, err := fieldPath(options.FilterField)
	if err != nil {
		return Page{}, 0, err
	}
	order, err := fieldPath(options.SortField)
	if err != nil {
		return Page{}, 0, err
	}

	query := client.Collection(path).Select()
	resolve := documentResolver(client)
	if len(filter) > 0 {
		switch options.Operator {
		case "==", "!=", ">", ">=", "<", "<=":
		default:
			return Page{}, 0, ErrQuery
		}
		if options.Operator != "==" {
			if len(order) > 0 && options.SortField != options.FilterField {
				return Page{}, 0, &codec.FieldError{Reason: "Com um filtro de desigualdade, ordene pelo mesmo campo do filtro."}
			}
			order = filter
		}
		value, err := codec.DecodeValue(options.Value, resolve)
		if err != nil {
			return Page{}, 0, err
		}
		query = query.WherePath(filter, options.Operator, value)
	} else if options.Value != "" {
		return Page{}, 0, ErrQuery
	}
	direction := firestore.Asc
	if options.Descending {
		direction = firestore.Desc
	}
	if len(order) > 0 {
		query = query.SelectPaths(order).OrderByPath(order, direction)
	}
	query = query.OrderBy(firestore.DocumentID, direction).Limit(pageSize)

	raw, _ := json.Marshal(struct {
		Session, Path string
		Options       QueryOptions
	}{session, path, options})
	scope := sha256.Sum256(raw)
	if token != "" {
		// Um valor indexado pode conter um campo grande com escapes Unicode.
		if len(token) > 12<<20 {
			return Page{}, 0, ErrCursor
		}
		decoded, err := base64.RawURLEncoding.DecodeString(token)
		var cursor queryCursor
		if err != nil || json.Unmarshal(decoded, &cursor) != nil || cursor.Scope != scope || !validID(cursor.ID) {
			return Page{}, 0, ErrCursor
		}
		if len(order) > 0 {
			fields, err := codec.DecodeDocument(cursor.Value, resolve)
			if err != nil || len(fields) != 1 {
				return Page{}, 0, ErrCursor
			}
			value, ok := fields["order"]
			if !ok {
				return Page{}, 0, ErrCursor
			}
			query = query.StartAfter(value, cursor.ID)
		} else {
			query = query.StartAfter(cursor.ID)
		}
	}

	page, reads, last, err := readDocumentPage(ctx, query, path)
	if err != nil || len(page.Items) < pageSize {
		return page, reads, err
	}
	cursor := queryCursor{Scope: scope, ID: last.Ref.ID}
	if len(order) > 0 {
		value, err := last.DataAtPath(order)
		if err != nil {
			return Page{}, reads, ErrCursor
		}
		cursor.Value, err = codec.EncodeDocument(map[string]any{"order": value}, project, database)
		if err != nil {
			return Page{}, reads, &codec.FieldError{Reason: "Esse valor de ordenação não pode ser usado no cursor."}
		}
	}
	encoded, _ := json.Marshal(cursor)
	page.Cursor = base64.RawURLEncoding.EncodeToString(encoded)
	return page, reads, nil
}
