package codec

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const MaxBatchDocuments = 100

type BatchError struct {
	Item int // Posição a partir de 1. Zero indica erro no array inteiro.
	Err  error
}

func (e *BatchError) Error() string { return e.Err.Error() }
func (e *BatchError) Unwrap() error { return e.Err }

// DecodeBatch valida o array e entrega os valores convertidos ao preflight local.
func DecodeBatch(text string, custom bool, resolve referenceResolver, accept func(id string, fields map[string]any) error) (int, error) {
	if !validUnicode(text) {
		return 0, &FieldError{Reason: "Sequência Unicode inválida."}
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if token, err := decoder.Token(); err != nil || token != json.Delim('[') {
		return 0, &FieldError{Reason: "Informe um array JSON de documentos."}
	}
	count := 0
	used := map[string]int{}
	for decoder.More() {
		if count == MaxBatchDocuments {
			return 0, &FieldError{Reason: "O lote pode ter no máximo 100 documentos."}
		}
		count++
		id, fields, err := readBatchItem(decoder, custom, resolve)
		if err == nil && custom {
			if first, ok := used[id]; ok {
				err = &FieldError{Path: "/id", Reason: fmt.Sprintf("ID repetido. A primeira ocorrência está no item %d.", first)}
			} else {
				used[id] = count
			}
		}
		if err == nil {
			err = accept(id, fields)
		}
		if err != nil {
			return 0, &BatchError{Item: count, Err: err}
		}
	}
	if token, err := decoder.Token(); err != nil || token != json.Delim(']') {
		return 0, &FieldError{Reason: "Array JSON incompleto."}
	}
	if _, err := decoder.Token(); err != io.EOF {
		return 0, &FieldError{Reason: "Informe um único array JSON."}
	}
	if count == 0 {
		return 0, &FieldError{Reason: "Inclua pelo menos um documento no lote."}
	}
	return count, nil
}

func readBatchItem(decoder *json.Decoder, custom bool, resolve referenceResolver) (string, map[string]any, error) {
	depth := 0
	if custom {
		depth = -1
	} // O envelope não faz parte da profundidade do documento.
	item, err := readJSON(decoder, "", depth)
	if err != nil {
		return "", nil, err
	}
	object, ok := item.(map[string]any)
	if !ok {
		return "", nil, &FieldError{Reason: "Cada item deve ser um objeto JSON."}
	}
	if !custom {
		fields, err := decodeMap(object, "", 0, resolve)
		return "", fields, err
	}
	if len(object) != 2 {
		return "", nil, &FieldError{Reason: "O modo personalizado exige exatamente os campos id e data."}
	}
	id, ok := object["id"].(string)
	if !ok || id == "" {
		return "", nil, &FieldError{Path: "/id", Reason: "Informe o ID como texto."}
	}
	data, ok := object["data"].(map[string]any)
	if !ok {
		return "", nil, &FieldError{Path: "/data", Reason: "O campo data deve ser um objeto JSON."}
	}
	fields, err := decodeMap(data, "/data", 0, resolve)
	return id, fields, err
}
