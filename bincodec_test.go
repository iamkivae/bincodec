package bincodec

import (
	"bytes"
	"testing"
)

// ---------------------------------------------------------------------------
// Primitive Encoder/Decoder round-trip tests
// ---------------------------------------------------------------------------

func TestEncoderDecoderRoundTrip(t *testing.T) {
	t.Parallel()

	enc := NewEncoder(32)
	enc.PutUint8(0xAB)
	enc.PutUint16(0x1234)
	enc.PutUint32(0xDEADBEEF)
	enc.PutUint64(0x0102030405060708)
	enc.PutInt32(-42)
	enc.PutInt64(-9876543210)
	enc.PutBool(true)
	enc.PutBool(false)
	enc.PutBytes([]byte("hello"))
	enc.PutString("world")

	dec := NewDecoder(enc.Bytes())

	u8, err := dec.Uint8()
	if err != nil || u8 != 0xAB {
		t.Fatalf("Uint8: got %x, err %v", u8, err)
	}
	u16, err := dec.Uint16()
	if err != nil || u16 != 0x1234 {
		t.Fatalf("Uint16: got %x, err %v", u16, err)
	}
	u32, err := dec.Uint32()
	if err != nil || u32 != 0xDEADBEEF {
		t.Fatalf("Uint32: got %x, err %v", u32, err)
	}
	u64, err := dec.Uint64()
	if err != nil || u64 != 0x0102030405060708 {
		t.Fatalf("Uint64: got %x, err %v", u64, err)
	}
	i32, err := dec.Int32()
	if err != nil || i32 != -42 {
		t.Fatalf("Int32: got %d, err %v", i32, err)
	}
	i64, err := dec.Int64()
	if err != nil || i64 != -9876543210 {
		t.Fatalf("Int64: got %d, err %v", i64, err)
	}
	b1, err := dec.Bool()
	if err != nil || b1 != true {
		t.Fatalf("Bool(true): got %v, err %v", b1, err)
	}
	b2, err := dec.Bool()
	if err != nil || b2 != false {
		t.Fatalf("Bool(false): got %v, err %v", b2, err)
	}
	bs, err := dec.Bytes()
	if err != nil || !bytes.Equal(bs, []byte("hello")) {
		t.Fatalf("Bytes: got %q, err %v", bs, err)
	}
	str, err := dec.String()
	if err != nil || str != "world" {
		t.Fatalf("String: got %q, err %v", str, err)
	}
	if dec.Remaining() != 0 {
		t.Fatalf("expected 0 remaining, got %d", dec.Remaining())
	}
}

func TestDecoderBufferTooShort(t *testing.T) {
	t.Parallel()

	dec := NewDecoder([]byte{0x01, 0x02})
	_, err := dec.Uint32()
	if err != ErrBufferTooShort {
		t.Fatalf("expected ErrBufferTooShort, got %v", err)
	}
}

func TestCheckVersion(t *testing.T) {
	t.Parallel()

	data := []byte{0x01, 0x00, 0x00, 0x00, 0x2A}
	dec, err := CheckVersion(data, 1)
	if err != nil {
		t.Fatalf("CheckVersion: %v", err)
	}
	v, _ := dec.Uint32()
	if v != 42 {
		t.Fatalf("expected 42, got %d", v)
	}

	_, err = CheckVersion(data, 2)
	if err != ErrVersionMismatch {
		t.Fatalf("expected ErrVersionMismatch, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// BinaryObject Encode/Decode round-trip tests
// ---------------------------------------------------------------------------

type testState struct {
	Version  uint8
	Offset   uint32
	Count    uint16
	Active   bool
	Score    int64
	Payload  []byte
}

var testStateSchema = []FieldDef{
	FUint8(),  // Version
	FUint32(), // Offset
	FUint16(), // Count
	FBool(),   // Active
	FInt64(),  // Score
	FBytes(),  // Payload
}

func (s *testState) Schema() []FieldDef { return testStateSchema }

func (s *testState) Get(i int) Value {
	switch i {
	case 0:
		return Uint8Val(s.Version)
	case 1:
		return Uint32Val(s.Offset)
	case 2:
		return Uint16Val(s.Count)
	case 3:
		return BoolVal(s.Active)
	case 4:
		return Int64Val(s.Score)
	case 5:
		return BytesVal(s.Payload)
	default:
		return Value{}
	}
}

func (s *testState) Set(i int, v Value) {
	switch i {
	case 0:
		s.Version = v.AsUint8()
	case 1:
		s.Offset = v.AsUint32()
	case 2:
		s.Count = v.AsUint16()
	case 3:
		s.Active = v.AsBool()
	case 4:
		s.Score = v.AsInt64()
	case 5:
		s.Payload = v.AsBytes()
	}
}

func TestBinaryObjectRoundTrip(t *testing.T) {
	t.Parallel()

	original := &testState{
		Version: 1,
		Offset:  1024,
		Count:   65535,
		Active:  true,
		Score:   -123456789,
		Payload: []byte("binary data"),
	}

	data, err := Encode(original)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	restored := &testState{}
	if err := Decode(data, restored); err != nil {
		t.Fatalf("Decode: %v", err)
	}

	if restored.Version != original.Version {
		t.Errorf("Version: got %d, want %d", restored.Version, original.Version)
	}
	if restored.Offset != original.Offset {
		t.Errorf("Offset: got %d, want %d", restored.Offset, original.Offset)
	}
	if restored.Count != original.Count {
		t.Errorf("Count: got %d, want %d", restored.Count, original.Count)
	}
	if restored.Active != original.Active {
		t.Errorf("Active: got %v, want %v", restored.Active, original.Active)
	}
	if restored.Score != original.Score {
		t.Errorf("Score: got %d, want %d", restored.Score, original.Score)
	}
	if !bytes.Equal(restored.Payload, original.Payload) {
		t.Errorf("Payload: got %q, want %q", restored.Payload, original.Payload)
	}
}

type testStringState struct {
	Label string
}

var testStringStateSchema = []FieldDef{
	FString(),
}

func (s *testStringState) Schema() []FieldDef { return testStringStateSchema }

func (s *testStringState) Get(i int) Value {
	switch i {
	case 0:
		return StringVal(s.Label)
	default:
		return Value{}
	}
}

func (s *testStringState) Set(i int, v Value) {
	switch i {
	case 0:
		s.Label = v.AsString()
	}
}

func TestBinaryObjectStringRoundTrip(t *testing.T) {
	t.Parallel()

	original := &testStringState{Label: "cursor-key"}
	data, err := Encode(original)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	restored := &testStringState{}
	if err := Decode(data, restored); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if restored.Label != original.Label {
		t.Errorf("Label: got %q, want %q", restored.Label, original.Label)
	}
}

func TestBinaryObjectEmptyBytes(t *testing.T) {
	t.Parallel()

	original := &testState{Version: 2, Payload: nil}
	data, err := Encode(original)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	restored := &testState{}
	if err := Decode(data, restored); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if len(restored.Payload) != 0 {
		t.Errorf("expected empty payload, got %q", restored.Payload)
	}
}

func TestDecodeTruncated(t *testing.T) {
	t.Parallel()

	original := &testState{Version: 1, Offset: 99}
	data, _ := Encode(original)

	// Truncate to 3 bytes (not enough for Version + Offset)
	restored := &testState{}
	err := Decode(data[:3], restored)
	if err != ErrBufferTooShort {
		t.Fatalf("expected ErrBufferTooShort, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// toSnakeCase tests (generator naming)
// ---------------------------------------------------------------------------

func TestToSnakeCase(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		want  string
	}{
		{"pagedState", "paged_state"},
		{"UserCursor", "user_cursor"},
		{"HTTPServer", "http_server"},
		{"simpleXMLParser", "simple_xml_parser"},
		{"A", "a"},
		{"already", "already"},
	}

	for _, tc := range cases {
		got := toSnakeCase(tc.input)
		if got != tc.want {
			t.Errorf("toSnakeCase(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func toSnakeCase(s string) string {
	var result []rune
	runes := []rune(s)
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := runes[i-1]
				if (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9') {
					result = append(result, '_')
				} else if prev >= 'A' && prev <= 'Z' && i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z' {
					result = append(result, '_')
				}
			}
			result = append(result, r+32)
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}
