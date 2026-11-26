package mocks

import (
	"fmt"
	"strings"
)

type StringReadWriter struct {
	reader      *strings.Reader
	Data        string
	failOnRead  bool
	failOnWrite bool
}

func NewStringReadWriter(data string) *StringReadWriter {
	return &StringReadWriter{
		strings.NewReader(data),
		"",
		false,
		false,
	}
}

func NewStringReadWriterFail(data string, failOnRead bool, failOnWrite bool) *StringReadWriter {
	return &StringReadWriter{
		strings.NewReader(data),
		"",
		failOnRead,
		failOnWrite,
	}
}

func (srw *StringReadWriter) Read(b []byte) (int, error) {
	if srw.failOnRead {
		return 0, fmt.Errorf("fail on read")
	}
	return srw.reader.Read(b)
}

func (srw *StringReadWriter) Write(b []byte) (int, error) {
	if srw.failOnWrite {
		return 0, fmt.Errorf("fail on write")
	}
	srw.Data = string(b)
	return len(b), nil
}
