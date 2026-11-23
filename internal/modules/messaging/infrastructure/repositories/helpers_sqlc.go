package repositories

import "encoding/json"

// jsonbMarshal marshals v to jsonb bytes, returning nil when empty so the query's COALESCE default
// ('[]'/'{}') applies (a nil []byte encodes as SQL NULL, which COALESCE replaces).
func jsonbMarshal(empty bool, v any) ([]byte, error) {
	if empty {
		return nil, nil
	}
	return json.Marshal(v)
}

// jsonbUnmarshal decodes jsonb bytes into dst (no-op on empty/NULL).
func jsonbUnmarshal(b []byte, dst any) error {
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, dst)
}
