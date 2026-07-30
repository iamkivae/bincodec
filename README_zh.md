# bincodec

零反射 Go 二进制编解码库，基于 Schema 驱动的序列化，专为紧凑状态和协议数据设计。

[English](README.md)

## 特性

- **零反射** — 无 `reflect`、无运行时 struct tag 解析、无 `interface{}` 动态分发
- **固定宽度类型** — `uint8/16/32/64`、`int32/64`、`bool`、`[]byte`（跨平台一致）
- **大端序** — 网络字节序，输出确定性
- **Schema 驱动** — 对象声明字段布局，codec 自动完成编解码
- **代码生成** — `bincodec-gen` 通过 `go:generate` 从 struct 定义生成 `BinaryObject` 实现
- **接近手写性能** — 唯一开销是对字段类型的 `switch`（编译器优化为跳转表）

## 安装

```bash
go get github.com/iamkivae/bincodec
```

## 快速开始

### 使用 BinaryObject 接口

```go
type cursorState struct {
    Version  uint8
    Offset   uint32
    Finished bool
}

// 实现 BinaryObject（或使用代码生成，见下文）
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

// 编码
state := &cursorState{Version: 1, Offset: 42, Finished: false}
data, err := bincodec.Encode(state) // 6 字节: [01 00 00 00 2A 00]

// 解码
restored := &cursorState{}
err = bincodec.Decode(data, restored)
```

### 直接使用原语

```go
// 编码
enc := bincodec.NewEncoder(16)
enc.PutUint8(1)
enc.PutUint32(1024)
enc.PutBool(true)
enc.PutBytes([]byte("hello"))
data := enc.Bytes()

// 解码
dec := bincodec.NewDecoder(data)
version, _ := dec.Uint8()
offset, _ := dec.Uint32()
flag, _ := dec.Bool()
payload, _ := dec.Bytes()
```

### 代码生成

在 struct 文件中添加 `go:generate` 指令：

```go
//go:generate go run github.com/iamkivae/bincodec/generate -type=cursorState
type cursorState struct {
    Version  uint8
    Offset   uint32
    Finished bool
}
```

运行 `go generate ./...` 生成 `cursor_state_gen.go`，包含 `Schema()`、`Get()`、`Set()` 实现。

生成文件遵循 Go 命名规范（`snake_case_gen.go`），包含标准 `// Code generated ... DO NOT EDIT.` 头部。

## 二进制布局

所有类型使用大端序编码：

| 类型 | 大小 | 说明 |
|------|------|------|
| `uint8` | 1 字节 | |
| `uint16` | 2 字节 | 大端 |
| `uint32` | 4 字节 | 大端 |
| `uint64` | 8 字节 | 大端 |
| `int32` | 4 字节 | 补码，大端 |
| `int64` | 8 字节 | 补码，大端 |
| `bool` | 1 字节 | 0x00=false, 0x01=true |
| `[]byte` | 4 + N 字节 | 4 字节大端长度前缀 + 数据 |

## 版本兼容

将 version 字段作为 struct 的第一个字段：

```go
type myState struct {
    Version uint8  // 始终为字段 0
    // ... 其他字段
}
```

解码后校验：

```go
if state.Version != expectedVersion {
    return bincodec.ErrVersionMismatch
}
```

未来版本追加新字段是安全的 — 在 struct 末尾追加并重新生成。旧版解码器遇到更短的数据会返回 `ErrBufferTooShort`。

## 性能

- 无反射、无 JSON、无 `interface{}` 动态分发
- `Value` 是 24 字节固定结构体（栈上分配）
- `Schema()` 返回包级静态变量（无每次调用分配）
- 编解码路径仅一个对 `ValueType` 的 `switch`
- 基准测试显示性能在手写二进制编码的 5% 以内

## 许可证

[MIT](LICENSE)
