package codec

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cloud.google.com/go/firestore"
	"google.golang.org/genproto/googleapis/type/latlng"
)

const maxDepth = 20

type referenceResolver func(string) *firestore.DocumentRef

var (
	integerSyntax   = regexp.MustCompile("^-?(0|[1-9][0-9]*)$")
	numberSyntax    = regexp.MustCompile("^-?(0|[1-9][0-9]*)(\\.[0-9]+)?([eE][+-]?[0-9]+)?$")
	timestampSyntax = regexp.MustCompile("^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$")
)

func DecodeDocument(text string, resolve referenceResolver) (map[string]any, error) {
	if !validUnicode(text) {
		return nil, &FieldError{Reason: "Sequência Unicode inválida."}
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	root, err := readJSON(decoder, "", 0)
	if err != nil {
		return nil, err
	}
	if _, err = decoder.Token(); err != io.EOF {
		return nil, &FieldError{Reason: "Informe um único objeto JSON."}
	}
	fields, ok := root.(map[string]any)
	if !ok {
		return nil, &FieldError{Reason: "O documento deve ser um objeto JSON."}
	}
	return decodeMap(fields, "", 0, resolve)
}

// Token detecta duplicidades após resolver escapes, antes de montar o mapa.
func readJSON(d *json.Decoder, path string, depth int) (any, error) {
	if depth > maxDepth+3 {
		return nil, &FieldError{path, "Profundidade acima do limite."}
	}
	token, err := d.Token()
	if err != nil {
		return nil, &FieldError{path, "JSON inválido ou incompleto."}
	}
	switch token {
	case json.Delim('{'):
		fields := map[string]any{}
		for d.More() {
			keyToken, err := d.Token()
			key, ok := keyToken.(string)
			if err != nil || !ok {
				return nil, &FieldError{path, "Chave de objeto inválida."}
			}
			child := fieldPath(path, key)
			if _, exists := fields[key]; exists {
				return nil, &FieldError{child, "Chave duplicada."}
			}
			value, err := readJSON(d, child, depth+1)
			if err != nil {
				return nil, err
			}
			fields[key] = value
		}
		if close, err := d.Token(); err != nil || close != json.Delim('}') {
			return nil, &FieldError{path, "Objeto JSON incompleto."}
		}
		return fields, nil
	case json.Delim('['):
		items := []any{}
		for d.More() {
			item, err := readJSON(d, path+"/"+strconv.Itoa(len(items)), depth+1)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		if close, err := d.Token(); err != nil || close != json.Delim(']') {
			return nil, &FieldError{path, "Array JSON incompleto."}
		}
		return items, nil
	default:
		return token, nil
	}
}

func fieldPath(path, key string) string {
	return path + "/" + strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}

// encoding/json aceita substituição de surrogates isolados. A entrada do FireGo exige pares válidos.
func validUnicode(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for i := 0; i < len(s)-1; i++ {
		if s[i] != '\\' {
			continue
		}
		i++
		if s[i] != 'u' || i+4 >= len(s) {
			continue
		}
		first, err := strconv.ParseUint(s[i+1:i+5], 16, 16)
		if err != nil {
			continue
		}
		i += 4
		if first >= 0xDC00 && first <= 0xDFFF {
			return false
		}
		if first >= 0xD800 && first <= 0xDBFF {
			if i+6 >= len(s) || s[i+1:i+3] != "\\u" {
				return false
			}
			second, err := strconv.ParseUint(s[i+3:i+7], 16, 16)
			if err != nil || second < 0xDC00 || second > 0xDFFF {
				return false
			}
			i += 6
		}
	}
	return true
}

func decodeMap(fields map[string]any, path string, depth int, resolve referenceResolver) (map[string]any, error) {
	result := make(map[string]any, len(fields))
	for key, value := range fields {
		child := fieldPath(path, key)
		if strings.HasPrefix(key, "$") {
			if !strings.HasPrefix(key, "$$") {
				return nil, &FieldError{child, "Use $$ para um nome de campo iniciado por $."}
			}
			key = key[1:]
		}
		if key == "" || len(key) > 1500 || (len(key) >= 4 && strings.HasPrefix(key, "__") && strings.HasSuffix(key, "__")) {
			return nil, &FieldError{child, "Nome de campo inválido no Firestore."}
		}
		decoded, err := decodeValue(value, child, depth, false, resolve)
		if err != nil {
			return nil, err
		}
		result[key] = decoded
	}
	return result, nil
}

func decodeValue(value any, path string, depth int, inArray bool, resolve referenceResolver) (any, error) {
	switch v := value.(type) {
	case json.Number:
		if integerSyntax.MatchString(string(v)) {
			return decodeInteger(string(v), path)
		}
		return decodeDouble(string(v), path, false)
	case map[string]any:
		for key, item := range v {
			if strings.HasPrefix(key, "$") && !strings.HasPrefix(key, "$$") {
				if len(v) != 1 {
					return nil, &FieldError{path, "Marcadores devem ocupar um objeto próprio."}
				}
				return decodeMarker(key, item, path, resolve)
			}
		}
		if depth >= maxDepth {
			return nil, &FieldError{path, "Profundidade acima do limite."}
		}
		return decodeMap(v, path, depth+1, resolve)
	case []any:
		if inArray {
			return nil, &FieldError{path, "Um array não pode conter outro array diretamente."}
		}
		if depth >= maxDepth {
			return nil, &FieldError{path, "Profundidade acima do limite."}
		}
		result := make([]any, len(v))
		for i, item := range v {
			found, err := decodeValue(item, path+"/"+strconv.Itoa(i), depth+1, true, resolve)
			if err != nil {
				return nil, err
			}
			result[i] = found
		}
		return result, nil
	default:
		return v, nil
	}
}

func decodeInteger(text, path string) (int64, error) {
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil || !integerSyntax.MatchString(text) {
		return 0, &FieldError{path, "Use um inteiro decimal de 64 bits."}
	}
	return value, nil
}

func decodeDouble(text, path string, special bool) (float64, error) {
	if special {
		switch text {
		case "NaN":
			return math.NaN(), nil
		case "Infinity":
			return math.Inf(1), nil
		case "-Infinity":
			return math.Inf(-1), nil
		}
	}
	value, err := strconv.ParseFloat(text, 64)
	mantissa := strings.SplitN(strings.ToLower(text), "e", 2)[0]
	if err != nil || !numberSyntax.MatchString(text) || math.IsInf(value, 0) ||
		(value == 0 && strings.ContainsAny(mantissa, "123456789")) {
		return 0, &FieldError{path, "Número fora do intervalo de double."}
	}
	return value, nil
}

func decodeMarker(marker string, value any, path string, resolve referenceResolver) (any, error) {
	if marker == "$geoPoint" {
		return decodeGeoPoint(value, path)
	}
	switch marker {
	case "$timestamp", "$reference", "$bytes", "$integer", "$double":
	default:
		return nil, &FieldError{path, "Marcador Extended JSON desconhecido."}
	}
	text, ok := value.(string)
	if !ok {
		return nil, &FieldError{path, "O marcador exige um valor em texto."}
	}
	switch marker {
	case "$integer":
		return decodeInteger(text, path)
	case "$double":
		return decodeDouble(text, path, true)
	case "$bytes":
		data, err := base64.StdEncoding.Strict().DecodeString(text)
		if err != nil || base64.StdEncoding.EncodeToString(data) != text {
			return nil, &FieldError{path, "Use Base64 padrão com preenchimento canônico."}
		}
		return data, nil
	case "$reference":
		if resolve != nil {
			if ref := resolve(text); ref != nil {
				return ref, nil
			}
		}
		return nil, &FieldError{path, "Informe um caminho relativo de documento no banco ativo."}
	default:
		instant, err := time.Parse(time.RFC3339Nano, text)
		utc := instant.UTC()
		if err != nil || !timestampSyntax.MatchString(text) || utc.Year() < 1 || utc.Year() > 9999 || utc.Nanosecond()%1000 != 0 {
			return nil, &FieldError{path, "Informe um timestamp RFC 3339 com fuso e precisão de microssegundos."}
		}
		return utc, nil
	}
}

func decodeGeoPoint(value any, path string) (*latlng.LatLng, error) {
	fields, ok := value.(map[string]any)
	if !ok || len(fields) != 2 {
		return nil, &FieldError{path, "Informe latitude e longitude no ponto geográfico."}
	}
	lat, hasLat := fields["latitude"].(json.Number)
	lng, hasLng := fields["longitude"].(json.Number)
	if !hasLat || !hasLng {
		return nil, &FieldError{path, "Latitude e longitude devem ser números."}
	}
	latitude, err := decodeDouble(string(lat), path+"/latitude", false)
	if err != nil {
		return nil, err
	}
	longitude, err := decodeDouble(string(lng), path+"/longitude", false)
	if err != nil {
		return nil, err
	}
	if math.Abs(latitude) > 90 || math.Abs(longitude) > 180 {
		return nil, &FieldError{path, "Latitude ou longitude fora do intervalo."}
	}
	return &latlng.LatLng{Latitude: latitude, Longitude: longitude}, nil
}
