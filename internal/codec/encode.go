package codec

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/genproto/googleapis/type/latlng"
)

// EncodeDocument preserves the Firestore types represented by FireGo Extended JSON.
func EncodeDocument(fields map[string]any, projectID, databaseID string) (string, error) {
	prefix := "projects/" + projectID + "/databases/" + databaseID + "/documents/"
	encoded, err := encode(fields, prefix, "")
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(encoded)
	return string(data), err
}

type FieldError struct {
	Path   string
	Reason string
}

func (e *FieldError) Error() string { return e.Path + ": " + e.Reason }

func encode(value any, prefix, path string) (any, error) {
	switch v := value.(type) {
	case nil, bool, string, int64:
		return v, nil
	case float64:
		switch {
		case math.IsNaN(v):
			return map[string]string{"$double": "NaN"}, nil
		case math.IsInf(v, 1):
			return map[string]string{"$double": "Infinity"}, nil
		case math.IsInf(v, -1):
			return map[string]string{"$double": "-Infinity"}, nil
		default:
			num := strconv.FormatFloat(v, 'g', -1, 64)
			if !strings.ContainsAny(num, ".eE") {
				num += ".0"
			}
			return json.Number(num), nil
		}
	case time.Time:
		utc := v.UTC()
		if utc.Year() < 1 || utc.Year() > 9999 || utc.Nanosecond()%1000 != 0 {
			return nil, &FieldError{path, "instante fora dos limites do Extended JSON"}
		}
		return map[string]string{"$timestamp": utc.Format(time.RFC3339Nano)}, nil
	case []byte:
		return map[string]string{"$bytes": base64.StdEncoding.EncodeToString(v)}, nil
	case *latlng.LatLng:
		if v == nil || math.IsNaN(v.Latitude) || math.IsNaN(v.Longitude) || math.Abs(v.Latitude) > 90 || math.Abs(v.Longitude) > 180 {
			return nil, &FieldError{path, "ponto geográfico inválido"}
		}
		return map[string]any{"$geoPoint": map[string]float64{"latitude": v.Latitude, "longitude": v.Longitude}}, nil
	case *firestore.DocumentRef:
		if v != nil {
			relative, ok := strings.CutPrefix(v.Path, prefix)
			if ok && relative != "" {
				return map[string]string{"$reference": relative}, nil
			}
		}
		return nil, &FieldError{path, "referência fora do banco ativo"}
	case []any:
		items := make([]any, len(v))
		for i, item := range v {
			found, err := encode(item, prefix, fmt.Sprintf("%s/%d", path, i))
			if err != nil {
				return nil, err
			}
			items[i] = found
		}
		return items, nil
	case map[string]any:
		fields := make(map[string]any, len(v))
		for key, item := range v {
			// Caminho do campo em JSON Pointer, sem incluir o valor.
			field := strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
			found, err := encode(item, prefix, path+"/"+field)
			if err != nil {
				return nil, err
			}
			if strings.HasPrefix(key, "$") {
				key = "$" + key
			}
			fields[key] = found
		}
		return fields, nil
	default:
		return nil, &FieldError{path, "tipo sem representação no Extended JSON"}
	}
}
