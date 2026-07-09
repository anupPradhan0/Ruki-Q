package jsonutil

import "encoding/json"

// MustMarshal encodes v or panics; use only when encoding known-safe structs.
func MustMarshal(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// Marshal encodes v as JSON for telemetry payloads.
func Marshal(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return b, nil
}
