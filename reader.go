package redisc

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"unsafe"
)

const NULL = RedisError("redis: null")

type RedisError string

func (e RedisError) Error() string { return string(e) }

func readFullLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return "", err
	}
	if len(line) < 2 {
		return "", errors.New("redisc: expected CRLF")
	}
	line = line[:len(line)-2]
	return unsafe.String(unsafe.SliceData(line), len(line)), nil
}

func ReadAny(r *bufio.Reader) (any, error) {
	head, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	switch head {
	case '+':
		{
			line, err := readFullLine(r)
			if err != nil {
				return nil, err
			}
			return line, nil
		}
	case '-':
		{
			line, err := readFullLine(r)
			if err != nil {
				return nil, err
			}
			return nil, RedisError(line)
		}
	case ':':
		{
			line, err := readFullLine(r)
			if err != nil {
				return nil, err
			}
			nv, err := strconv.ParseInt(line, 10, 64)
			if err != nil {
				return nil, err
			}
			return nv, nil
		}
	case '$':
		{
			line, err := readFullLine(r)
			if err != nil {
				return nil, err
			}
			nv, err := strconv.ParseInt(line, 10, 64)
			if err != nil {
				return nil, err
			}
			if nv < 0 {
				return nil, NULL
			}
			bs, err := readN(r, int(nv))
			if err != nil {
				return nil, err
			}
			if err = readNewline(r); err != nil {
				return nil, err
			}
			return string(bs), nil
		}
	case '*':
		{
			line, err := readFullLine(r)
			if err != nil {
				return nil, err
			}
			nv, err := strconv.ParseInt(line, 10, 64)
			if err != nil {
				return nil, err
			}
			if nv < 0 {
				return nil, NULL
			}
			if nv == 0 {
				return []any{}, nil
			}
			var lst = make([]any, 0, nv)
			for {
				ele, err := ReadAny(r)
				if err != nil {
					return nil, err
				}
				lst = append(lst, ele)
				if len(lst) == int(nv) {
					break
				}
			}
			return lst, nil
		}
	}
	return nil, fmt.Errorf("redisc: unexpect head, only RESP2 is supported")
}

func readN(r *bufio.Reader, nv int) ([]byte, error) {
	rtmp := make([]byte, nv)
	_, err := io.ReadFull(r, rtmp)
	return rtmp, err
}

func readNewline(r *bufio.Reader) error {
	b, err := r.ReadByte()
	if err != nil {
		return err
	}
	if b != '\r' {
		return errors.New("redisc: expected CR")
	}
	b, err = r.ReadByte()
	if err != nil {
		return err
	}
	if b != '\n' {
		return errors.New("redisc: expected LF")
	}
	return nil
}
