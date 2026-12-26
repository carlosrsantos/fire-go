package codec

import (
	"errors"
	"math"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/genproto/googleapis/type/latlng"
)

func TestEncodeDocument(t *testing.T) {
	fields := map[string]any{
		"integer":      int64(9007199254740993),
		"double":       float64(42),
		"negativeZero": math.Copysign(0, -1),
		"special":      []any{math.NaN(), math.Inf(1), math.Inf(-1)},
		"$timestamp":   "campo literal",
		"stamp":        time.Date(2026, 12, 25, 10, 30, 0, 123456000, time.FixedZone("BRT", -3*3600)),
		"point":        &latlng.LatLng{Latitude: -23.55, Longitude: -46.63},
		"bytes":        []byte{0, 1, 2, 255},
		"ref":          &firestore.DocumentRef{Path: "projects/demo-firego/databases/(default)/documents/lojas/sp"},
		"empty":        []any{map[string]any{}, []any{}, nil, true},
	}
	got, err := EncodeDocument(fields, "demo-firego", "(default)")
	if err != nil {
		t.Fatal(err)
	}
	want := `{"$$timestamp":"campo literal","bytes":{"$bytes":"AAEC/w=="},"double":42.0,"empty":[{},[],null,true],"integer":9007199254740993,"negativeZero":-0.0,"point":{"$geoPoint":{"latitude":-23.55,"longitude":-46.63}},"ref":{"$reference":"lojas/sp"},"special":[{"$double":"NaN"},{"$double":"Infinity"},{"$double":"-Infinity"}],"stamp":{"$timestamp":"2026-12-25T13:30:00.123456Z"}}`
	if got != want {
		t.Fatalf("JSON inesperado: %s", got)
	}
}

func TestRejectUnsupportedField(t *testing.T) {
	for _, value := range []any{
		firestore.Vector64{1, 2},
		&firestore.DocumentRef{Path: "projects/outro/databases/(default)/documents/lojas/sp"},
		&firestore.DocumentRef{Path: "projects/demo-firego/databases/outro/documents/lojas/sp"},
	} {
		got, err := EncodeDocument(map[string]any{"irmão": true, "campo": []any{value}}, "demo-firego", "(default)")
		var field *FieldError
		if got != "" || !errors.As(err, &field) || field.Path != "/campo/0" {
			t.Fatalf("resposta inesperada: %q, %v", got, err)
		}
	}
}
