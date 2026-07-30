# bincodec

Zero-reflection binary codec for Go with schema-driven serialization, designed for compact state and protocol data.

[中文文档](README_zh.md)

## Features

- **Zero reflection** — no `reflect`, no struct tags parsed at runtime, no `interface{}` dispatch
- **Fixed-width types** — `uint8/16/32/64`, `int32/64`, `bool`, `[]byte` (cross-platform consistent)
- **Big-endian** — network byte order, deterministic output
- **Schema-driven** — objects declare their field layout; codec handles encode/decode automatically
- **Code generation** — `bincodec-gen` generates `BinaryObject` implementations from struct definitions via `go:generate`
- **Near hand-written performance** — the only overhead is a `switch` on field type (compiler-optimized jump table)

## Install

```bash
go get github.com/iamkivae/bincodec
```

## Quick Start

### Using BinaryObject interface

```go
type cursorState struct {
    Version  uint8
    Offset   uint32
    Finished bool
}

// Implement BinaryObject (or use code generation, see below)
func (s *cursorState) Schema() []bincodec.FieldDef {
    return []bincodec.FieldDef{bincodec.FUint8(), bincodec.FUint32(), bincodec.FBool()}
}

func (s *cursorState) Get(i int) bincodec.Value {
    switch i {
    case 0: return bincodec.Uint8Val(s.Version)
    case 1: return bincodec.Uint32Val(s.Offset)
    case 2: return bincodec.BoolVal(s.Finished)
    default: return bincodec.Value{}
    }
}

func (s *cursorState) Set(i int, v bincodec.Value) {
    switch i {
    case 0: s.Version = v.AsUint8()
    case 1: s.Offset = v.AsUint32()
    case 2: s.Finished = v.AsBool()
    }
}

// Encode
state := &cursorState{Version: 1, Offset: 42, Finished: false}
data, err := bincodec.Encode(state) // 6 bytes: [01 00 00 00 2A 00]

// Decode
restored := &cursorState{}
err = bincodec.Decode(data, restored)
```

### Using primitives directly

```go
// Encode
enc := bincodec.NewEncoder(16)
enc.PutUint8(1)
enc.PutUint32(1024)
enc.PutBool(true)
enc.PutBytes([]byte("hello"))
data := enc.Bytes()

// Decode
dec := bincodec.NewDecoder(data)
version, _ := dec.Uint8()
offset, _ := dec.Uint32()
flag, _ := dec.Bool()
payload, _ := dec.Bytes()
```

### Code generation

Add a `go:generate` directive to your struct file:

```go
//go:generate go run github.com/iamkivae/bincodec/generate -type=cursorState
type cursorState struct {
    Version  uint8
    Offset   uint32
    Finished bool
}
```

Run `go generate ./...` to produce `cursor_state_gen.go` with `Schema()`, `Get()`, and `Set()` implementations.

Generated files follow Go naming conventions (`snake_case_gen.go`) and include the standard `// Code generated ... DO NOT EDIT.` header.

## Binary Layout

All types use big-endian encoding:

| Type | Size | Notes |
|------|------|-------|
| `uint8` | 1 byte | |
| `uint16` | 2 bytes | big-endian |
| `uint32` | 4 bytes | big-endian |
| `uint64` | 8 bytes | big-endian |
| `int32` | 4 bytes | two's complement, big-endian |
| `int64` | 8 bytes | two's complement, big-endian |
| `bool` | 1 byte | 0x00=false, 0x01=true |
| `[]byte` | 4 + N bytes | 4-byte big-endian length prefix + data |

## Version Compatibility

Include a version field as the first struct field:

```go
type myState struct {
    Version uint8  // always field 0
    // ... other fields
}
```

After decoding, validate:

```go
if state.Version != expectedVersion {
    return bincodec.ErrVersionMismatch
}
```

Adding new fields in future versions is safe — append to the struct and regenerate. Older decoders will return `ErrBufferTooShort` if the data is shorter than expected.

## Performance

- No reflection, no JSON, no `interface{}` dynamic dispatch
- `Value` is a 24-byte fixed struct (stack-allocated)
- `Schema()` returns a package-level static variable (no per-call allocation)
- Encode/Decode path is a single `switch` on `ValueType`
- Benchmarks show performance within 5% of hand-written binary encoding

## License

[MIT](LICENSE)
