package domain

import (
	"testing"
)

func TestJSONRaw_Value(t *testing.T) {
	// nil JSONRaw -> (nil, nil)
	var jNil JSONRaw
	v, err := jNil.Value()
	if err != nil {
		t.Fatalf("nil Value() error = %v", err)
	}
	if v != nil {
		t.Fatalf("nil Value() = %v, want nil", v)
	}

	// empty JSONRaw -> (nil, nil)
	jEmpty := JSONRaw{}
	v, err = jEmpty.Value()
	if err != nil {
		t.Fatalf("empty Value() error = %v", err)
	}
	if v != nil {
		t.Fatalf("empty Value() = %v, want nil", v)
	}

	// non-empty JSONRaw -> string bytes
	jObj := JSONRaw(`{"a":1}`)
	v, err = jObj.Value()
	if err != nil {
		t.Fatalf("non-empty Value() error = %v", err)
	}
	s, ok := v.(string)
	if !ok {
		t.Fatalf("non-empty Value() type = %T, want string", v)
	}
	if s != `{"a":1}` {
		t.Fatalf("non-empty Value() = %q, want %q", s, `{"a":1}`)
	}
}

func TestJSONRaw_Scan(t *testing.T) {
	// Scan(nil) -> "null"
	var jn JSONRaw
	if err := jn.Scan(nil); err != nil {
		t.Fatalf("Scan(nil) error = %v", err)
	}
	if string(jn) != "null" {
		t.Fatalf("Scan(nil) = %q, want %q", string(jn), "null")
	}

	// Scan([]byte) round-trip
	var jb JSONRaw
	if err := jb.Scan([]byte(`{"b":2}`)); err != nil {
		t.Fatalf("Scan([]byte) error = %v", err)
	}
	if string(jb) != `{"b":2}` {
		t.Fatalf("Scan([]byte) = %q, want %q", string(jb), `{"b":2}`)
	}
	// Verify Scan copied the bytes (mutating source must not affect result)
	src := []byte(`{"c":3}`)
	var jc JSONRaw
	if err := jc.Scan(src); err != nil {
		t.Fatalf("Scan(copy) error = %v", err)
	}
	src[2] = 'X'
	if string(jc) != `{"c":3}` {
		t.Fatalf("Scan did not copy bytes: got %q", string(jc))
	}

	// Scan(string) round-trip
	var js JSONRaw
	if err := js.Scan(`[1,2,3]`); err != nil {
		t.Fatalf("Scan(string) error = %v", err)
	}
	if string(js) != `[1,2,3]` {
		t.Fatalf("Scan(string) = %q, want %q", string(js), `[1,2,3]`)
	}

	// Scan(empty []byte) -> zero-length JSONRaw
	var je JSONRaw
	if err := je.Scan([]byte{}); err != nil {
		t.Fatalf("Scan(empty) error = %v", err)
	}
	if len(je) != 0 {
		t.Fatalf("Scan(empty) len = %d, want 0", len(je))
	}

	// Scan(unsupported) -> error
	var jerr JSONRaw
	if err := jerr.Scan(12345); err == nil {
		t.Fatalf("Scan(int) expected error, got nil")
	}
}

func TestJSONRaw_MarshalJSON(t *testing.T) {
	// Object unchanged
	jObj := JSONRaw(`{"x":1,"y":[2,3]}`)
	b, err := jObj.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON(obj) error = %v", err)
	}
	if string(b) != `{"x":1,"y":[2,3]}` {
		t.Fatalf("MarshalJSON(obj) = %q, want unchanged", string(b))
	}

	// Array unchanged
	jArr := JSONRaw(`["a","b"]`)
	b, err = jArr.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON(arr) error = %v", err)
	}
	if string(b) != `["a","b"]` {
		t.Fatalf("MarshalJSON(arr) = %q, want unchanged", string(b))
	}
}

func TestJSONRaw_UnmarshalJSON(t *testing.T) {
	var j JSONRaw
	if err := j.UnmarshalJSON([]byte(`{"k":"v"}`)); err != nil {
		t.Fatalf("UnmarshalJSON error = %v", err)
	}
	if string(j) != `{"k":"v"}` {
		t.Fatalf("UnmarshalJSON = %q, want %q", string(j), `{"k":"v"}`)
	}

	// json.RawMessage.UnmarshalJSON copies bytes verbatim without validating
	// content (mirrors datatypes.JSON): it stores the raw bytes and returns nil.
	var jraw JSONRaw
	if err := jraw.UnmarshalJSON([]byte(`{invalid`)); err != nil {
		t.Fatalf("UnmarshalJSON(raw) error = %v", err)
	}
	if string(jraw) != `{invalid` {
		t.Fatalf("UnmarshalJSON(raw) = %q, want verbatim copy", string(jraw))
	}
}
