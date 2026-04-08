package protocol

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Reader struct {
	reader *bufio.Reader
}

func NewReader(rd io.Reader) *Reader {
	return &Reader{
		reader: bufio.NewReaderSize(rd, 64*1024),
	}
}

func (r *Reader) ReadCommand() (*RESPValue, error) {
	firstByte, err := r.reader.Peek(1)
	if err != nil {
		return nil, err
	}

	if firstByte[0] == byte(Array) {
		return r.readArray()
	}
	return r.readInlineCommand()
}

func (r *Reader) readInlineCommand() (*RESPValue, error) {
	line, err := r.readLine()
	if err != nil {
		return nil, err
	}

	line = strings.TrimSpace(line)
	if line == "" {
		return nil, fmt.Errorf("empty command")
	}

	tokens := strings.Fields(line)
	elements := make([]*RESPValue, 0, len(tokens))
	for _, token := range tokens {
		elements = append(elements, NewBulkString(token))
	}

	return NewArray(elements), nil
}

func (r *Reader) readValue() (*RESPValue, error) {
	typeByte, err := r.reader.ReadByte()
	if err != nil {
		return nil, err
	}

	switch RESPType(typeByte) {
	case SimpleString:
		return r.readSimpleString()
	case Error:
		return r.readError()
	case Integer:
		return r.readInteger()
	case BulkString:
		return r.readBulkString()
	case Array:
		return r.readArrayBody()
	default:
		return nil, fmt.Errorf("unknown RESP type byte: %c", typeByte)
	}
}

func (r *Reader) readSimpleString() (*RESPValue, error) {
	line, err := r.readLine()
	if err != nil {
		return nil, err
	}
	return NewSimpleString(line), nil
}

func (r *Reader) readError() (*RESPValue, error) {
	line, err := r.readLine()
	if err != nil {
		return nil, err
	}
	return NewError(line), nil
}

func (r *Reader) readInteger() (*RESPValue, error) {
	line, err := r.readLine()
	if err != nil {
		return nil, err
	}

	num, parseErr := strconv.ParseInt(line, 10, 64)
	if parseErr != nil {
		return nil, fmt.Errorf("invalid integer: %s", line)
	}

	return NewInteger(num), nil
}

func (r *Reader) readBulkString() (*RESPValue, error) {
	line, err := r.readLine()
	if err != nil {
		return nil, err
	}

	length, parseErr := strconv.Atoi(line)
	if parseErr != nil {
		return nil, fmt.Errorf("invalid bulk string length: %s", line)
	}

	if length == -1 {
		return NewNullBulkString(), nil
	}

	if length < 0 {
		return nil, fmt.Errorf("negative bulk string length: %d", length)
	}

	buf := make([]byte, length+2)
	_, err = io.ReadFull(r.reader, buf)
	if err != nil {
		return nil, fmt.Errorf("reading bulk string data: %w", err)
	}

	return NewBulkString(string(buf[:length])), nil
}

func (r *Reader) readArray() (*RESPValue, error) {
	_, err := r.reader.ReadByte()
	if err != nil {
		return nil, err
	}
	return r.readArrayBody()
}

func (r *Reader) readArrayBody() (*RESPValue, error) {
	line, err := r.readLine()
	if err != nil {
		return nil, err
	}

	count, parseErr := strconv.Atoi(line)
	if parseErr != nil {
		return nil, fmt.Errorf("invalid array length: %s", line)
	}

	if count == -1 {
		return NewNullArray(), nil
	}

	if count < 0 {
		return nil, fmt.Errorf("negative array length: %d", count)
	}

	elements := make([]*RESPValue, 0, count)
	for i := 0; i < count; i++ {
		element, err := r.readValue()
		if err != nil {
			return nil, fmt.Errorf("reading array element %d: %w", i, err)
		}
		elements = append(elements, element)
	}

	return NewArray(elements), nil
}

func (r *Reader) readLine() (string, error) {
	line, err := r.reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	if len(line) >= 2 && line[len(line)-2] == '\r' {
		return line[:len(line)-2], nil
	}

	return strings.TrimRight(line, "\r\n"), nil
}
