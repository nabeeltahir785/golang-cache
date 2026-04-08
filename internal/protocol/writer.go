package protocol

import (
	"bufio"
	"io"
	"strconv"
)

type Writer struct {
	writer *bufio.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		writer: bufio.NewWriterSize(w, 64*1024),
	}
}

func (w *Writer) WriteValue(value *RESPValue) error {
	if value == nil {
		return w.writeNullBulkString()
	}

	switch value.Type {
	case SimpleString:
		return w.writeSimpleString(value.Str)
	case Error:
		return w.writeError(value.Str)
	case Integer:
		return w.writeInteger(value.Num)
	case BulkString:
		if value.IsNull {
			return w.writeNullBulkString()
		}
		return w.writeBulkString(value.Str)
	case Array:
		if value.IsNull {
			return w.writeNullArray()
		}
		return w.writeArray(value.Array)
	default:
		return w.writeError("ERR unknown value type")
	}
}

func (w *Writer) Flush() error {
	return w.writer.Flush()
}

func (w *Writer) writeSimpleString(s string) error {
	_, err := w.writer.WriteString("+" + s + CRLF)
	return err
}

func (w *Writer) writeError(msg string) error {
	_, err := w.writer.WriteString("-" + msg + CRLF)
	return err
}

func (w *Writer) writeInteger(n int64) error {
	_, err := w.writer.WriteString(":" + strconv.FormatInt(n, 10) + CRLF)
	return err
}

func (w *Writer) writeBulkString(s string) error {
	header := "$" + strconv.Itoa(len(s)) + CRLF
	_, err := w.writer.WriteString(header + s + CRLF)
	return err
}

func (w *Writer) writeNullBulkString() error {
	_, err := w.writer.WriteString("$-1" + CRLF)
	return err
}

func (w *Writer) writeArray(elements []*RESPValue) error {
	header := "*" + strconv.Itoa(len(elements)) + CRLF
	if _, err := w.writer.WriteString(header); err != nil {
		return err
	}

	for _, element := range elements {
		if err := w.WriteValue(element); err != nil {
			return err
		}
	}

	return nil
}

func (w *Writer) writeNullArray() error {
	_, err := w.writer.WriteString("*-1" + CRLF)
	return err
}
