package codec

import (
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/genproto/googleapis/type/latlng"
)

const maxDocumentBytes = 1 << 20
const maxFieldBytes = maxDocumentBytes - 89

// CheckDocumentSize aplica o cálculo de armazenamento aos valores já convertidos.
func CheckDocumentSize(path string, fields map[string]any) error {
	size, err := mapSize(fields, "")
	if err != nil {
		return err
	}
	if documentNameSize(path)+size > maxDocumentBytes {
		return &FieldError{Reason: "O documento ultrapassa o limite de 1 MiB."}
	}
	return nil
}

func documentNameSize(path string) int {
	// Cada segmento adiciona um byte ao tamanho, inclusive o último.
	return len(path) + 1 + 16
}

func mapSize(fields map[string]any, path string) (int, error) {
	size := 32
	for key, value := range fields {
		child := fieldPath(path, key)
		amount, err := fieldSize(value, child)
		if err != nil {
			return 0, err
		}
		size += len(key) + 1 + amount
	}
	return size, nil
}

func fieldSize(value any, path string) (int, error) {
	size := 0
	switch v := value.(type) {
	case nil, bool:
		size = 1
	case int64, float64, time.Time:
		size = 8
	case string:
		size = len(v) + 1
	case []byte:
		size = len(v)
	case *latlng.LatLng:
		size = 16
	case *firestore.DocumentRef:
		_, relative, _ := strings.Cut(v.Path, "/documents/")
		size = documentNameSize(relative)
	case []any:
		for index, item := range v {
			n, err := fieldSize(item, path+"/"+strconv.Itoa(index))
			if err != nil {
				return 0, err
			}
			size += n
		}
	case map[string]any:
		var err error
		size, err = mapSize(v, path)
		if err != nil {
			return 0, err
		}
	default:
		return 0, &FieldError{path, "Tipo de campo desconhecido."}
	}
	if size > maxFieldBytes {
		return 0, &FieldError{path, "O valor do campo ultrapassa o limite de tamanho do Firestore."}
	}
	return size, nil
}
