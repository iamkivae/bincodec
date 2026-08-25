package bincodec

import "fmt"

// ---------------------------------------------------------------------------
// ValueType
// ---------------------------------------------------------------------------

// ValueType describes the binary encoding type of a single field in a BinaryObject.
type ValueType uint8

const (
	TypeUint8  ValueType = iota // 1 byte
	TypeUint16                  // 2 bytes big-endian
	TypeUint32                  // 4 bytes big-endian
	TypeUint64                  // 8 bytes big-endian
	TypeInt32                   // 4 bytes big-endian (signed)
	TypeInt64                   // 8 bytes big-endian (signed)
	TypeBool                    // 1 byte (0x00/0x01)
	TypeBytes                   // 4-byte big-endian length prefix + data
	TypeString                  // 4-byte big-endian length prefix + UTF-8 data
)

// fixedSize returns the byte width of fixed-size types. Returns 0 for variable-length types.
func (t ValueType) fixedSize() int {
	switch t {
	case TypeUint8, TypeBool:
		return 1
	case TypeUint16:
		return 2
	case TypeUint32, TypeInt32:
		return 4
	case TypeUint64, TypeInt64:
		return 8
	default:
		return 0
	}
}

// ---------------------------------------------------------------------------
// Value — type-safe value container without interface{}
// ---------------------------------------------------------------------------

// Value is a fixed-layout tagged union holding a single field's value.
//
// Non-Bytes types are zero-allocation (only the Num field is used).
// No interface{}, no reflection, no dynamic type assertion.
type Value struct {
	// Type identifies which value is currently held.
	Type ValueType
	// Num stores all fixed-width values:
	//   - Uint8/16/32/64: stored directly
	//   - Int32/64: stored as two's complement uint64
	//   - Bool: 0=false, 1=true
	Num uint64
	// Data is used only for TypeBytes (variable-length byte slice).
	Data []byte
	// Str is used only for TypeString (variable-length UTF-8 string).
	Str string
}

// Value constructors.

func Uint8Val(v uint8) Value   { return Value{Type: TypeUint8, Num: uint64(v)} }
func Uint16Val(v uint16) Value { return Value{Type: TypeUint16, Num: uint64(v)} }
func Uint32Val(v uint32) Value { return Value{Type: TypeUint32, Num: uint64(v)} }
func Uint64Val(v uint64) Value { return Value{Type: TypeUint64, Num: v} }
func Int32Val(v int32) Value   { return Value{Type: TypeInt32, Num: uint64(uint32(v))} }
func Int64Val(v int64) Value   { return Value{Type: TypeInt64, Num: uint64(v)} }
func BoolVal(v bool) Value {
	if v {
		return Value{Type: TypeBool, Num: 1}
	}
	return Value{Type: TypeBool, Num: 0}
}
func BytesVal(v []byte) Value  { return Value{Type: TypeBytes, Data: v} }
func StringVal(v string) Value { return Value{Type: TypeString, Str: v} }

// Value extractors.

func (v Value) AsUint8() uint8   { return uint8(v.Num) }
func (v Value) AsUint16() uint16 { return uint16(v.Num) }
func (v Value) AsUint32() uint32 { return uint32(v.Num) }
func (v Value) AsUint64() uint64 { return v.Num }
func (v Value) AsInt32() int32   { return int32(uint32(v.Num)) }
func (v Value) AsInt64() int64   { return int64(v.Num) }
func (v Value) AsBool() bool     { return v.Num != 0 }
func (v Value) AsBytes() []byte   { return v.Data }
func (v Value) AsString() string  { return v.Str }

// ---------------------------------------------------------------------------
// FieldDef
// ---------------------------------------------------------------------------

// FieldDef describes the type of a single field in a BinaryObject.
// The position in the slice returned by Schema() defines the encoding order.
type FieldDef struct {
	Type ValueType
}

// FieldDef constructors.

func FUint8() FieldDef  { return FieldDef{Type: TypeUint8} }
func FUint16() FieldDef { return FieldDef{Type: TypeUint16} }
func FUint32() FieldDef { return FieldDef{Type: TypeUint32} }
func FUint64() FieldDef { return FieldDef{Type: TypeUint64} }
func FInt32() FieldDef  { return FieldDef{Type: TypeInt32} }
func FInt64() FieldDef  { return FieldDef{Type: TypeInt64} }
func FBool() FieldDef   { return FieldDef{Type: TypeBool} }
func FBytes() FieldDef   { return FieldDef{Type: TypeBytes} }
func FString() FieldDef  { return FieldDef{Type: TypeString} }

// ---------------------------------------------------------------------------
// BinaryObject interface
// ---------------------------------------------------------------------------

// BinaryObject declares its own field layout; the codec handles encoding/decoding automatically.
//
// Implementors declare field order and types via Schema(),
// and provide indexed access to field values via Get/Set.
//
// Example:
//
//	type myState struct {
//	    Offset   uint32
//	    Finished bool
//	}
//
//	func (s *myState) Schema() []bincodec.FieldDef {
//	    return []bincodec.FieldDef{bincodec.FUint32(), bincodec.FBool()}
//	}
//
//	func (s *myState) Get(i int) bincodec.Value {
//	    switch i {
//	    case 0: return bincodec.Uint32Val(s.Offset)
//	    case 1: return bincodec.BoolVal(s.Finished)
//	    default: return bincodec.Value{}
//	    }
//	}
//
//	func (s *myState) Set(i int, v bincodec.Value) {
//	    switch i {
//	    case 0: s.Offset = v.AsUint32()
//	    case 1: s.Finished = v.AsBool()
//	    }
//	}
type BinaryObject interface {
	// Schema returns the field definition list. List order is the binary encoding order.
	Schema() []FieldDef

	// Get returns the value of the field at the given index. Called during Encode.
	Get(index int) Value

	// Set sets the value of the field at the given index. Called during Decode.
	Set(index int, v Value)
}

// ---------------------------------------------------------------------------
// Encode / Decode
// ---------------------------------------------------------------------------

// Encode serializes obj into a binary byte slice following the field order defined by obj.Schema().
//
// Zero reflection, zero JSON, zero dynamic types.
// Performance is near hand-written binary encoding.
func Encode(obj BinaryObject) ([]byte, error) {
	fields := obj.Schema()

	capacity := 0
	for i, f := range fields {
		if f.Type == TypeBytes {
			capacity += 4 + len(obj.Get(i).Data)
		} else if f.Type == TypeString {
			capacity += 4 + len(obj.Get(i).Str)
		} else {
			capacity += f.Type.fixedSize()
		}
	}

	enc := NewEncoder(capacity)
	for i, f := range fields {
		v := obj.Get(i)
		switch f.Type {
		case TypeUint8:
			enc.PutUint8(v.AsUint8())
		case TypeUint16:
			enc.PutUint16(v.AsUint16())
		case TypeUint32:
			enc.PutUint32(v.AsUint32())
		case TypeUint64:
			enc.PutUint64(v.AsUint64())
		case TypeInt32:
			enc.PutInt32(v.AsInt32())
		case TypeInt64:
			enc.PutInt64(v.AsInt64())
		case TypeBool:
			enc.PutBool(v.AsBool())
		case TypeBytes:
			enc.PutBytes(v.AsBytes())
		case TypeString:
			enc.PutString(v.AsString())
		default:
			return nil, fmt.Errorf("bincodec: unsupported field type %d at index %d", f.Type, i)
		}
	}
	return enc.Bytes(), nil
}

// Decode deserializes data into obj following the field order defined by obj.Schema().
//
// Returns ErrBufferTooShort if data is insufficient.
// Zero reflection, zero JSON, zero dynamic types.
func Decode(data []byte, obj BinaryObject) error {
	fields := obj.Schema()
	dec := NewDecoder(data)

	for i, f := range fields {
		switch f.Type {
		case TypeUint8:
			v, err := dec.Uint8()
			if err != nil {
				return err
			}
			obj.Set(i, Uint8Val(v))
		case TypeUint16:
			v, err := dec.Uint16()
			if err != nil {
				return err
			}
			obj.Set(i, Uint16Val(v))
		case TypeUint32:
			v, err := dec.Uint32()
			if err != nil {
				return err
			}
			obj.Set(i, Uint32Val(v))
		case TypeUint64:
			v, err := dec.Uint64()
			if err != nil {
				return err
			}
			obj.Set(i, Uint64Val(v))
		case TypeInt32:
			v, err := dec.Int32()
			if err != nil {
				return err
			}
			obj.Set(i, Int32Val(v))
		case TypeInt64:
			v, err := dec.Int64()
			if err != nil {
				return err
			}
			obj.Set(i, Int64Val(v))
		case TypeBool:
			v, err := dec.Bool()
			if err != nil {
				return err
			}
			obj.Set(i, BoolVal(v))
		case TypeBytes:
			v, err := dec.Bytes()
			if err != nil {
				return err
			}
			obj.Set(i, BytesVal(v))
		case TypeString:
			v, err := dec.String()
			if err != nil {
				return err
			}
			obj.Set(i, StringVal(v))
		default:
			return fmt.Errorf("bincodec: unsupported field type %d at index %d", f.Type, i)
		}
	}
	return nil
}
