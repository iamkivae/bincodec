// Package bincodec provides a lightweight fixed-width binary encoding/decoding toolkit.
//
// Design goals:
//   - Zero reflection, zero JSON, zero interface{} dynamic dispatch
//   - Fixed-width types (cross-platform safe: amd64/arm64/32bit consistent)
//   - Big-endian byte order (network byte order)
//   - Near hand-written binary encoding performance
//   - Minimal memory allocation
//
// Use cases:
//   - Pagination cookie encoding/decoding
//   - Backend-defined cursor state
//   - Internal tokens and binary state
//
// This package is NOT a general-purpose serialization framework.
// Each consumer defines its own field order and semantics via the
// BinaryObject interface or hand-written Encode/Decode using the primitives.
package bincodec

import (
	"encoding/binary"
	"errors"
)

// Predefined errors.
var (
	// ErrBufferTooShort is returned when the decoder runs out of data.
	ErrBufferTooShort = errors.New("bincodec: buffer too short")
	// ErrVersionMismatch is returned when the version field does not match.
	ErrVersionMismatch = errors.New("bincodec: version mismatch")
)

// ---------------------------------------------------------------------------
// Encoder
// ---------------------------------------------------------------------------

// Encoder writes fixed-width fields in big-endian order to an internal buffer.
//
// Usage:
//
//	enc := bincodec.NewEncoder(16)
//	enc.PutUint8(1)
//	enc.PutUint32(offset)
//	enc.PutBool(finished)
//	data := enc.Bytes()
type Encoder struct {
	buf []byte
}

// NewEncoder creates an encoder with pre-allocated capacity (reduces reallocation).
func NewEncoder(capacity int) *Encoder {
	return &Encoder{buf: make([]byte, 0, capacity)}
}

// PutUint8 writes a 1-byte unsigned integer.
func (e *Encoder) PutUint8(v uint8) {
	e.buf = append(e.buf, v)
}

// PutUint16 writes a 2-byte big-endian unsigned integer.
func (e *Encoder) PutUint16(v uint16) {
	e.buf = binary.BigEndian.AppendUint16(e.buf, v)
}

// PutUint32 writes a 4-byte big-endian unsigned integer.
func (e *Encoder) PutUint32(v uint32) {
	e.buf = binary.BigEndian.AppendUint32(e.buf, v)
}

// PutUint64 writes an 8-byte big-endian unsigned integer.
func (e *Encoder) PutUint64(v uint64) {
	e.buf = binary.BigEndian.AppendUint64(e.buf, v)
}

// PutInt32 writes a 4-byte big-endian signed integer.
func (e *Encoder) PutInt32(v int32) {
	e.buf = binary.BigEndian.AppendUint32(e.buf, uint32(v))
}

// PutInt64 writes an 8-byte big-endian signed integer.
func (e *Encoder) PutInt64(v int64) {
	e.buf = binary.BigEndian.AppendUint64(e.buf, uint64(v))
}

// PutBool writes a 1-byte boolean (0x00=false, 0x01=true).
func (e *Encoder) PutBool(v bool) {
	if v {
		e.buf = append(e.buf, 1)
	} else {
		e.buf = append(e.buf, 0)
	}
}

// PutBytes writes a variable-length byte slice (4-byte big-endian length prefix + data).
// A nil slice is encoded as length 0.
func (e *Encoder) PutBytes(v []byte) {
	e.PutUint32(uint32(len(v)))
	e.buf = append(e.buf, v...)
}

// PutString writes a variable-length UTF-8 string (4-byte big-endian length prefix + data).
// An empty string is encoded as length 0.
func (e *Encoder) PutString(v string) {
	e.PutUint32(uint32(len(v)))
	e.buf = append(e.buf, v...)
}

// Bytes returns the encoded byte slice.
func (e *Encoder) Bytes() []byte {
	return e.buf
}

// Len returns the number of bytes encoded so far.
func (e *Encoder) Len() int {
	return len(e.buf)
}

// Reset clears the buffer (retains the underlying array to avoid reallocation).
func (e *Encoder) Reset() {
	e.buf = e.buf[:0]
}

// ---------------------------------------------------------------------------
// Decoder
// ---------------------------------------------------------------------------

// Decoder reads fixed-width fields in big-endian order from a byte slice.
//
// All read methods return ErrBufferTooShort when data is insufficient.
// Callers should stop decoding after the first error.
//
// Usage:
//
//	dec := bincodec.NewDecoder(data)
//	version, err := dec.Uint8()
//	offset, err := dec.Uint32()
//	finished, err := dec.Bool()
type Decoder struct {
	data []byte
	pos  int
}

// NewDecoder creates a decoder over the given data.
func NewDecoder(data []byte) *Decoder {
	return &Decoder{data: data}
}

// Uint8 reads a 1-byte unsigned integer.
func (d *Decoder) Uint8() (uint8, error) {
	if d.pos+1 > len(d.data) {
		return 0, ErrBufferTooShort
	}
	v := d.data[d.pos]
	d.pos++
	return v, nil
}

// Uint16 reads a 2-byte big-endian unsigned integer.
func (d *Decoder) Uint16() (uint16, error) {
	if d.pos+2 > len(d.data) {
		return 0, ErrBufferTooShort
	}
	v := binary.BigEndian.Uint16(d.data[d.pos:])
	d.pos += 2
	return v, nil
}

// Uint32 reads a 4-byte big-endian unsigned integer.
func (d *Decoder) Uint32() (uint32, error) {
	if d.pos+4 > len(d.data) {
		return 0, ErrBufferTooShort
	}
	v := binary.BigEndian.Uint32(d.data[d.pos:])
	d.pos += 4
	return v, nil
}

// Uint64 reads an 8-byte big-endian unsigned integer.
func (d *Decoder) Uint64() (uint64, error) {
	if d.pos+8 > len(d.data) {
		return 0, ErrBufferTooShort
	}
	v := binary.BigEndian.Uint64(d.data[d.pos:])
	d.pos += 8
	return v, nil
}

// Int32 reads a 4-byte big-endian signed integer.
func (d *Decoder) Int32() (int32, error) {
	v, err := d.Uint32()
	return int32(v), err
}

// Int64 reads an 8-byte big-endian signed integer.
func (d *Decoder) Int64() (int64, error) {
	v, err := d.Uint64()
	return int64(v), err
}

// Bool reads a 1-byte boolean.
func (d *Decoder) Bool() (bool, error) {
	v, err := d.Uint8()
	return v != 0, err
}

// Bytes reads a variable-length byte slice (4-byte big-endian length prefix + data).
// The returned slice is a sub-slice of the original data (zero-copy); callers must not modify it.
func (d *Decoder) Bytes() ([]byte, error) {
	length, err := d.Uint32()
	if err != nil {
		return nil, err
	}
	if d.pos+int(length) > len(d.data) {
		return nil, ErrBufferTooShort
	}
	v := d.data[d.pos : d.pos+int(length)]
	d.pos += int(length)
	return v, nil
}

// String reads a variable-length UTF-8 string (4-byte big-endian length prefix + data).
func (d *Decoder) String() (string, error) {
	b, err := d.Bytes()
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Remaining returns the number of unread bytes.
func (d *Decoder) Remaining() int {
	return len(d.data) - d.pos
}

// RemainingBytes returns the unread portion as a byte slice (zero-copy).
func (d *Decoder) RemainingBytes() []byte {
	return d.data[d.pos:]
}

// Pos returns the current read position.
func (d *Decoder) Pos() int {
	return d.pos
}

// ---------------------------------------------------------------------------
// Version helper
// ---------------------------------------------------------------------------

// CheckVersion reads the first byte as a version number and compares it to expected.
// Returns ErrVersionMismatch if they differ.
func CheckVersion(data []byte, expected uint8) (*Decoder, error) {
	dec := NewDecoder(data)
	version, err := dec.Uint8()
	if err != nil {
		return nil, err
	}
	if version != expected {
		return nil, ErrVersionMismatch
	}
	return dec, nil
}
