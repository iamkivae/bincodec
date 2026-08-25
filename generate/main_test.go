package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFieldGoType(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{`package sample
type T struct { X uint8 }`, "uint8"},
		{`package sample
type T struct { X []byte }`, "[]byte"},
		{`package sample
type T struct { X string }`, "string"},
	}
	for _, tc := range tests {
		got, err := fieldGoTypeFromStruct(t, tc.src)
		if err != nil {
			t.Fatalf("parse %q: %v", tc.src, err)
		}
		if got != tc.want {
			t.Fatalf("got %q, want %q", got, tc.want)
		}
	}
}

func TestParseStructWithBytes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wire.go")
	const src = `package sample

type Response struct {
	Code  uint8
	Error []byte
	PID   uint32
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	fields, err := parseStruct(path, "Response")
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 3 {
		t.Fatalf("fields = %d", len(fields))
	}
	if fields[1].GoType != "[]byte" || fields[1].Name != "Error" {
		t.Fatalf("unexpected field: %+v", fields[1])
	}
}

func TestGenerateIncludesBytesHelpers(t *testing.T) {
	code := string(generate("Response", []fieldInfo{
		{Name: "Error", GoType: "[]byte", Index: 0},
	}, "github.com/iamkivae/bincodec", "wire.go"))
	for _, want := range []string{
		"bincodec.FBytes()",
		"bincodec.BytesVal(s.Error)",
		"s.Error = v.AsBytes()",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %q in generated code:\n%s", want, code)
		}
	}
}

func TestParseStructWithString(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wire.go")
	const src = `package sample

type Token struct {
	Kind  uint8
	Value string
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	fields, err := parseStruct(path, "Token")
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 2 {
		t.Fatalf("fields = %d", len(fields))
	}
	if fields[1].GoType != "string" || fields[1].Name != "Value" {
		t.Fatalf("unexpected field: %+v", fields[1])
	}
}

func TestGenerateIncludesStringHelpers(t *testing.T) {
	code := string(generate("Token", []fieldInfo{
		{Name: "Value", GoType: "string", Index: 0},
	}, "github.com/iamkivae/bincodec", "wire.go"))
	for _, want := range []string{
		"bincodec.FString()",
		"bincodec.StringVal(s.Value)",
		"s.Value = v.AsString()",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %q in generated code:\n%s", want, code)
		}
	}
}

func fieldGoTypeFromStruct(t *testing.T, src string) (string, error) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", src, 0)
	if err != nil {
		return "", err
	}
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}
		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			for _, field := range structType.Fields.List {
				return fieldGoType(field.Type)
			}
		}
	}
	return "", nil
}
