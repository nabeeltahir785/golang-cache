package protocol

import (
	"fmt"
	"strconv"
)

type RESPType byte

const (
	SimpleString RESPType = '+'
	Error        RESPType = '-'
	Integer      RESPType = ':'
	BulkString   RESPType = '$'
	Array        RESPType = '*'
)

const CRLF = "\r\n"

type RESPValue struct {
	Type   RESPType
	Str    string
	Num    int64
	Array  []*RESPValue
	IsNull bool
}

func NewSimpleString(s string) *RESPValue {
	return &RESPValue{Type: SimpleString, Str: s}
}

func NewError(msg string) *RESPValue {
	return &RESPValue{Type: Error, Str: msg}
}

func NewErrorf(format string, args ...interface{}) *RESPValue {
	return &RESPValue{Type: Error, Str: fmt.Sprintf(format, args...)}
}

func NewInteger(n int64) *RESPValue {
	return &RESPValue{Type: Integer, Num: n}
}

func NewBulkString(s string) *RESPValue {
	return &RESPValue{Type: BulkString, Str: s}
}

func NewNullBulkString() *RESPValue {
	return &RESPValue{Type: BulkString, IsNull: true}
}

func NewArray(elements []*RESPValue) *RESPValue {
	return &RESPValue{Type: Array, Array: elements}
}

func NewNullArray() *RESPValue {
	return &RESPValue{Type: Array, IsNull: true}
}

var OK = NewSimpleString("OK")

var PONG = NewSimpleString("PONG")

func ErrWrongNumberOfArgs(cmd string) *RESPValue {
	return NewErrorf("ERR wrong number of arguments for '%s' command", cmd)
}

func ErrUnknownCommand(cmd string) *RESPValue {
	return NewErrorf("ERR unknown command '%s'", cmd)
}

var ErrWrongType = NewError("WRONGTYPE Operation against a key holding the wrong kind of value")

var ErrNotInteger = NewError("ERR value is not an integer or out of range")

var ErrSyntax = NewError("ERR syntax error")

func (v *RESPValue) ToStringSlice() []string {
	if v.Type != Array || v.IsNull {
		return nil
	}

	result := make([]string, 0, len(v.Array))
	for _, element := range v.Array {
		result = append(result, element.Str)
	}
	return result
}

func (v *RESPValue) AsInt() (int64, error) {
	return strconv.ParseInt(v.Str, 10, 64)
}
