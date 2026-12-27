package explorer

import (
	"context"
	"strings"

	"cloud.google.com/go/firestore"
)

func validWriteID(id string) bool {
	return validID(id) && !(len(id) >= 4 && strings.HasPrefix(id, "__") && strings.HasSuffix(id, "__"))
}

// ValidCreatePath aceita apenas segmentos de coleção e IDs permitidos na criação.
func ValidCreatePath(collection, id string) bool {
	if !ValidPath(collection, false) || !ValidPath(collection+"/"+id, true) || !validWriteID(id) {
		return false
	}
	for _, segment := range strings.Split(collection, "/") {
		if !validWriteID(segment) {
			return false
		}
	}
	return true
}

func CreateDocument(ctx context.Context, doc *firestore.DocumentRef, fields map[string]any) error {
	_, err := doc.Create(ctx, fields)
	return err
}
