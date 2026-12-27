package codec

import (
	"errors"
	"strings"
	"testing"

	"cloud.google.com/go/firestore"
)

func TestDecodeRoundTrip(t *testing.T) {
	input := `{"$$timestamp":"literal","bytes":{"$bytes":"AQID"},"double":42.0,"geo":{"$geoPoint":{"latitude":-23.55,"longitude":-46.63}},"max":9223372036854775807,"min":{"$integer":"-9223372036854775808"},"preciso":9007199254740993,"ref":{"$reference":"lojas/sp"},"special":[{"$double":"NaN"},{"$double":"Infinity"},{"$double":"-Infinity"}],"stamp":{"$timestamp":"2026-12-25T13:30:00.123456Z"},"zero":-0.0}`
	fields, err := DecodeDocument(input, func(path string) *firestore.DocumentRef {
		if path != "lojas/sp" {
			return nil
		}
		return &firestore.DocumentRef{Path: "projects/demo-firego/databases/(default)/documents/" + path}
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := EncodeDocument(fields, "demo-firego", "(default)")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(input, `{"$integer":"-9223372036854775808"}`, `-9223372036854775808`, 1)
	if got != want {
		t.Fatalf("ida e volta: %s", got)
	}
}

func TestDecodeRejectsInvalidValues(t *testing.T) {
	for _, tc := range []struct{ input, path string }{
		{`[]`, ""}, {`{} {}`, ""}, {`{"a":}`, "/a"},
		{`{"a":1,"\u0061":2}`, "/a"}, {`{"a":"\uD800"}`, ""}, {`{"a":"\uDC00"}`, ""},
		{`{"a":9223372036854775808}`, "/a"}, {`{"a":1e999}`, "/a"}, {`{"a":1e-999}`, "/a"},
		{`{"a":{"$integer":"+1"}}`, "/a"}, {`{"a":{"$double":"1_0"}}`, "/a"},
		{`{"a":{"$bytes":"AB=="}}`, "/a"}, {`{"a":{"$timestamp":"2026-12-25T13:30:00.1234567Z"}}`, "/a"},
		{`{"a":{"$geoPoint":{"latitude":91,"longitude":0}}}`, "/a"},
		{`{"a":{"$reference":"lojas"}}`, "/a"}, {`{"a":{"$vector":[1,2]}}`, "/a"},
		{`{"a":{"$integer":"42","x":1}}`, "/a"}, {`{"$integer":"42"}`, "/$integer"},
		{`{"a":[[1]]}`, "/a/0"}, {`{"__reservado__":1}`, "/__reservado__"},
	} {
		_, err := DecodeDocument(tc.input, nil)
		var field *FieldError
		if !errors.As(err, &field) || field.Path != tc.path {
			t.Fatalf("%s: %v", tc.input, err)
		}
	}
	if _, err := DecodeDocument(`{"par":"\uD83D\uDE00","literal":"\\uD800","zero":0.0e-999,"data":"2026-12-25"}`, nil); err != nil {
		t.Fatal(err)
	}
}

func TestCreateLimits(t *testing.T) {
	nested := func(n int) string { return strings.Repeat(`{"x":`, n) + "{}" + strings.Repeat("}", n) }
	if _, err := DecodeDocument(nested(20), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeDocument(nested(21), nil); err == nil {
		t.Fatal("profundidade excessiva aceita")
	}
	if err := CheckDocumentSize("lojas/sp", map[string]any{"a": strings.Repeat("a", maxFieldBytes)}); err == nil {
		t.Fatal("campo excessivo aceito")
	}
	if err := CheckDocumentSize("lojas/sp", map[string]any{"a": strings.Repeat("a", maxDocumentBytes/2), "b": strings.Repeat("b", maxDocumentBytes/2)}); err == nil {
		t.Fatal("documento excessivo aceito")
	}
	if err := CheckDocumentSize("lojas/sp", map[string]any{"a": "pequeno"}); err != nil {
		t.Fatal(err)
	}
}
