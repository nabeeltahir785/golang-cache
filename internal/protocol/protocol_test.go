package protocol

import (
	"bytes"
	"testing"
)

func TestNewSimpleString(t *testing.T) {
	v := NewSimpleString("OK")
	if v.Type != SimpleString {
		t.Errorf("expected SimpleString type, got %v", v.Type)
	}
	if v.Str != "OK" {
		t.Errorf("expected 'OK', got '%s'", v.Str)
	}
}

func TestNewError(t *testing.T) {
	v := NewError("ERR something went wrong")
	if v.Type != Error {
		t.Errorf("expected Error type, got %v", v.Type)
	}
	if v.Str != "ERR something went wrong" {
		t.Errorf("expected error message, got '%s'", v.Str)
	}
}

func TestNewErrorf(t *testing.T) {
	v := NewErrorf("ERR unknown command '%s'", "FOO")
	if v.Str != "ERR unknown command 'FOO'" {
		t.Errorf("expected formatted error, got '%s'", v.Str)
	}
}

func TestNewInteger(t *testing.T) {
	v := NewInteger(42)
	if v.Type != Integer {
		t.Errorf("expected Integer type, got %v", v.Type)
	}
	if v.Num != 42 {
		t.Errorf("expected 42, got %d", v.Num)
	}
}

func TestNewBulkString(t *testing.T) {
	v := NewBulkString("hello")
	if v.Type != BulkString {
		t.Errorf("expected BulkString type, got %v", v.Type)
	}
	if v.Str != "hello" {
		t.Errorf("expected 'hello', got '%s'", v.Str)
	}
	if v.IsNull {
		t.Error("expected non-null bulk string")
	}
}

func TestNewNullBulkString(t *testing.T) {
	v := NewNullBulkString()
	if !v.IsNull {
		t.Error("expected null bulk string")
	}
}

func TestNewArray(t *testing.T) {
	elements := []*RESPValue{
		NewBulkString("a"),
		NewBulkString("b"),
	}
	v := NewArray(elements)
	if v.Type != Array {
		t.Errorf("expected Array type, got %v", v.Type)
	}
	if len(v.Array) != 2 {
		t.Errorf("expected 2 elements, got %d", len(v.Array))
	}
}

func TestNewNullArray(t *testing.T) {
	v := NewNullArray()
	if !v.IsNull {
		t.Error("expected null array")
	}
}

func TestErrWrongNumberOfArgs(t *testing.T) {
	v := ErrWrongNumberOfArgs("SET")
	if v.Type != Error {
		t.Error("expected Error type")
	}
	if v.Str != "ERR wrong number of arguments for 'SET' command" {
		t.Errorf("unexpected error message: %s", v.Str)
	}
}

func TestErrUnknownCommand(t *testing.T) {
	v := ErrUnknownCommand("FOOBAR")
	if v.Str != "ERR unknown command 'FOOBAR'" {
		t.Errorf("unexpected error message: %s", v.Str)
	}
}

func TestToStringSlice(t *testing.T) {
	arr := NewArray([]*RESPValue{
		NewBulkString("SET"),
		NewBulkString("key"),
		NewBulkString("value"),
	})

	result := arr.ToStringSlice()
	if len(result) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(result))
	}
	if result[0] != "SET" || result[1] != "key" || result[2] != "value" {
		t.Errorf("unexpected slice: %v", result)
	}
}

func TestToStringSliceNullArray(t *testing.T) {
	v := NewNullArray()
	result := v.ToStringSlice()
	if result != nil {
		t.Error("expected nil for null array")
	}
}

func TestToStringSliceNonArray(t *testing.T) {
	v := NewSimpleString("OK")
	result := v.ToStringSlice()
	if result != nil {
		t.Error("expected nil for non-array type")
	}
}

func TestAsInt(t *testing.T) {
	v := NewBulkString("12345")
	num, err := v.AsInt()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if num != 12345 {
		t.Errorf("expected 12345, got %d", num)
	}
}

func TestAsIntInvalid(t *testing.T) {
	v := NewBulkString("notanumber")
	_, err := v.AsInt()
	if err == nil {
		t.Error("expected error for non-integer string")
	}
}

func TestReaderRESPArray(t *testing.T) {
	input := "*3\r\n$3\r\nSET\r\n$3\r\nkey\r\n$5\r\nvalue\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	value, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	args := value.ToStringSlice()
	if len(args) != 3 {
		t.Fatalf("expected 3 args, got %d", len(args))
	}
	if args[0] != "SET" || args[1] != "key" || args[2] != "value" {
		t.Errorf("unexpected args: %v", args)
	}
}

func TestReaderInlineCommand(t *testing.T) {
	input := "PING\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	value, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	args := value.ToStringSlice()
	if len(args) != 1 || args[0] != "PING" {
		t.Errorf("expected [PING], got %v", args)
	}
}

func TestReaderInlineMultipleArgs(t *testing.T) {
	input := "SET key value\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	value, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	args := value.ToStringSlice()
	if len(args) != 3 {
		t.Fatalf("expected 3 args, got %d", len(args))
	}
}

func TestReaderNullBulkString(t *testing.T) {
	input := "*1\r\n$-1\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	value, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !value.Array[0].IsNull {
		t.Error("expected null bulk string")
	}
}

func TestReaderNullArray(t *testing.T) {
	input := "*-1\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	value, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !value.IsNull {
		t.Error("expected null array")
	}
}

func TestReaderInteger(t *testing.T) {
	input := "*1\r\n:42\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	value, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if value.Array[0].Type != Integer || value.Array[0].Num != 42 {
		t.Errorf("expected integer 42, got %v", value.Array[0])
	}
}

func TestReaderSimpleString(t *testing.T) {
	input := "*1\r\n+OK\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	value, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if value.Array[0].Type != SimpleString || value.Array[0].Str != "OK" {
		t.Errorf("expected simple string 'OK', got %v", value.Array[0])
	}
}

func TestReaderError(t *testing.T) {
	input := "*1\r\n-ERR test\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	value, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if value.Array[0].Type != Error || value.Array[0].Str != "ERR test" {
		t.Errorf("expected error 'ERR test', got %v", value.Array[0])
	}
}

func TestReaderEmptyInline(t *testing.T) {
	input := "\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	_, err := reader.ReadCommand()
	if err == nil {
		t.Error("expected error for empty command")
	}
}

func TestReaderMultipleCommands(t *testing.T) {
	input := "PING\r\nSET key value\r\n"
	reader := NewReader(bytes.NewBufferString(input))

	cmd1, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error reading first command: %v", err)
	}
	if cmd1.ToStringSlice()[0] != "PING" {
		t.Error("expected PING")
	}

	cmd2, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("unexpected error reading second command: %v", err)
	}
	args := cmd2.ToStringSlice()
	if len(args) != 3 || args[0] != "SET" {
		t.Errorf("expected SET command, got %v", args)
	}
}

func TestReaderEOF(t *testing.T) {
	reader := NewReader(bytes.NewBufferString(""))
	_, err := reader.ReadCommand()
	if err == nil {
		t.Error("expected EOF error")
	}
}

func TestWriterSimpleString(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewSimpleString("OK"))
	writer.Flush()

	if buf.String() != "+OK\r\n" {
		t.Errorf("expected '+OK\\r\\n', got '%s'", buf.String())
	}
}

func TestWriterError(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewError("ERR test"))
	writer.Flush()

	if buf.String() != "-ERR test\r\n" {
		t.Errorf("expected '-ERR test\\r\\n', got '%s'", buf.String())
	}
}

func TestWriterInteger(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewInteger(42))
	writer.Flush()

	if buf.String() != ":42\r\n" {
		t.Errorf("expected ':42\\r\\n', got '%s'", buf.String())
	}
}

func TestWriterBulkString(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewBulkString("hello"))
	writer.Flush()

	expected := "$5\r\nhello\r\n"
	if buf.String() != expected {
		t.Errorf("expected '%s', got '%s'", expected, buf.String())
	}
}

func TestWriterNullBulkString(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewNullBulkString())
	writer.Flush()

	if buf.String() != "$-1\r\n" {
		t.Errorf("expected '$-1\\r\\n', got '%s'", buf.String())
	}
}

func TestWriterArray(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewArray([]*RESPValue{
		NewBulkString("a"),
		NewBulkString("b"),
	}))
	writer.Flush()

	expected := "*2\r\n$1\r\na\r\n$1\r\nb\r\n"
	if buf.String() != expected {
		t.Errorf("expected '%s', got '%s'", expected, buf.String())
	}
}

func TestWriterNullArray(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewNullArray())
	writer.Flush()

	if buf.String() != "*-1\r\n" {
		t.Errorf("expected '*-1\\r\\n', got '%s'", buf.String())
	}
}

func TestWriterNilValue(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(nil)
	writer.Flush()

	if buf.String() != "$-1\r\n" {
		t.Errorf("expected null bulk string for nil, got '%s'", buf.String())
	}
}

func TestWriterEmptyArray(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewArray([]*RESPValue{}))
	writer.Flush()

	if buf.String() != "*0\r\n" {
		t.Errorf("expected '*0\\r\\n', got '%s'", buf.String())
	}
}

func TestWriterNestedArray(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	inner := NewArray([]*RESPValue{NewInteger(1)})
	outer := NewArray([]*RESPValue{inner})
	writer.WriteValue(outer)
	writer.Flush()

	expected := "*1\r\n*1\r\n:1\r\n"
	if buf.String() != expected {
		t.Errorf("expected '%s', got '%s'", expected, buf.String())
	}
}

func TestWriterNegativeInteger(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewInteger(-100))
	writer.Flush()

	if buf.String() != ":-100\r\n" {
		t.Errorf("expected ':-100\\r\\n', got '%s'", buf.String())
	}
}

func TestWriterEmptyBulkString(t *testing.T) {
	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(NewBulkString(""))
	writer.Flush()

	if buf.String() != "$0\r\n\r\n" {
		t.Errorf("expected '$0\\r\\n\\r\\n', got '%s'", buf.String())
	}
}

func TestRoundTripRESPArray(t *testing.T) {
	original := NewArray([]*RESPValue{
		NewBulkString("SET"),
		NewBulkString("mykey"),
		NewBulkString("myvalue"),
	})

	var buf bytes.Buffer
	writer := NewWriter(&buf)
	writer.WriteValue(original)
	writer.Flush()

	reader := NewReader(&buf)
	parsed, err := reader.ReadCommand()
	if err != nil {
		t.Fatalf("round-trip read failed: %v", err)
	}

	args := parsed.ToStringSlice()
	if len(args) != 3 || args[0] != "SET" || args[1] != "mykey" || args[2] != "myvalue" {
		t.Errorf("round-trip mismatch: %v", args)
	}
}
