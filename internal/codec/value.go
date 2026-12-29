package codec

import (
	"encoding/json"
	"io"
	"strings"
)

// DecodeValue converte um literal Extended JSON para o filtro de uma consulta.
func DecodeValue(text string, resolve referenceResolver) (any, error) {
	if !validUnicode(text) {
		return nil, &FieldError{Reason: "Sequência Unicode inválida."}
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	literal, err := readJSON(decoder, "", 0)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, &FieldError{Reason: "Informe um único valor Extended JSON."}
	}
	return decodeValue(literal, "", 0, false, resolve)
}
