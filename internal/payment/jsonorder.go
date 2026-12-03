package payment

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// orderedField preserves the insertion order of a JSON object. Cryptomus
// signs base64(json_body) and Jackson keeps the order of the Map it was given,
// so the order must survive parsing of a callback.
type orderedField struct {
	Key string
	Raw json.RawMessage
}

// parseOrderedObject decodes a top-level JSON object without reordering its
// fields. Nested values are kept as raw JSON so they are re-emitted byte for
// byte (modulo insignificant whitespace).
func parseOrderedObject(data []byte) ([]orderedField, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("payment: malformed JSON body: %w", err)
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, errors.New("payment: malformed JSON body: expected object")
	}

	var fields []orderedField
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("payment: malformed JSON body: %w", err)
		}
		key, ok := tok.(string)
		if !ok {
			return nil, errors.New("payment: malformed JSON body: object key expected")
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("payment: malformed JSON body: %w", err)
		}
		fields = append(fields, orderedField{Key: key, Raw: raw})
	}
	if _, err := dec.Token(); err != nil { // closing '}'
		return nil, fmt.Errorf("payment: malformed JSON body: %w", err)
	}
	return fields, nil
}

// marshalOrdered re-encodes fields in their original order, optionally
// dropping one top-level key (Cryptomus removes "sign").
func marshalOrdered(fields []orderedField, dropKey string) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	first := true
	for _, field := range fields {
		if field.Key == dropKey {
			continue
		}
		if !first {
			buf.WriteByte(',')
		}
		first = false
		key, err := marshalJSONNoEscape(field.Key)
		if err != nil {
			return nil, err
		}
		buf.Write(key)
		buf.WriteByte(':')
		var compact bytes.Buffer
		if err := json.Compact(&compact, field.Raw); err != nil {
			return nil, fmt.Errorf("payment: malformed JSON value for %q: %w", field.Key, err)
		}
		buf.Write(compact.Bytes())
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// marshalOrderedValues builds a JSON object in the supplied order. It is used
// by Cryptomus Create so the body that is signed is exactly the body that is
// sent.
type orderedValue struct {
	Key   string
	Value any
}

func marshalOrderedValues(values []orderedValue) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, item := range values {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, err := marshalJSONNoEscape(item.Key)
		if err != nil {
			return nil, err
		}
		buf.Write(key)
		buf.WriteByte(':')
		value, err := marshalJSONNoEscape(item.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// marshalJSONNoEscape marshals without Go's default HTML escaping, which
// would otherwise corrupt signatures over URLs containing '&'.
func marshalJSONNoEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte{'\n'}), nil
}

func orderedValueOf(fields []orderedField, key string) (json.RawMessage, bool) {
	for _, field := range fields {
		if field.Key == key {
			return field.Raw, true
		}
	}
	return nil, false
}
