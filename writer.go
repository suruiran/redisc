package redisc

import (
	"bufio"
	"encoding"
	"fmt"
	"strconv"
)

func WriteArgs(w *bufio.Writer, args []any) error {
	err := w.WriteByte('*')
	if err != nil {
		return err
	}
	err = writeLen(w, len(args))
	if err != nil {
		return err
	}

	for _, arg := range args {
		err := writeArgv(w, arg)
		if err != nil {
			return err
		}
	}
	return w.Flush()
}

func writeLen(w *bufio.Writer, n int) error {
	_, err := w.WriteString(strconv.FormatInt(int64(n), 10))
	if err != nil {
		return err
	}
	return wCrlf(w)
}

func writeArgv(w *bufio.Writer, v any) error {
	switch v := v.(type) {
	case nil:
		return wString(w, "")
	case string:
		return wString(w, v)
	case []byte:
		return wBytes(w, v)
	case int:
		return wInt(w, int64(v))
	case int8:
		return wInt(w, int64(v))
	case int16:
		return wInt(w, int64(v))
	case int32:
		return wInt(w, int64(v))
	case int64:
		return wInt(w, int64(v))
	case uint:
		return wUint(w, uint64(v))
	case uint8:
		return wUint(w, uint64(v))
	case uint16:
		return wUint(w, uint64(v))
	case uint32:
		return wUint(w, uint64(v))
	case uint64:
		return wUint(w, uint64(v))
	case float32:
		return wFloat(w, float64(v))
	case float64:
		return wFloat(w, float64(v))
	case bool:
		if v {
			return wInt(w, 1)
		} else {
			return wInt(w, 0)
		}
	case encoding.BinaryMarshaler:
		b, err := v.MarshalBinary()
		if err != nil {
			return err
		}
		return wBytes(w, b)
	default:
		return fmt.Errorf(
			"redis: can't marshal %T (implement encoding.BinaryMarshaler)", v)
	}
}

func wBytes(w *bufio.Writer, b []byte) error {
	err := w.WriteByte('$')
	if err != nil {
		return err
	}
	err = writeLen(w, len(b))
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	if err != nil {
		return err
	}
	return wCrlf(w)
}

func wString(w *bufio.Writer, s string) error {
	return wBytes(w, []byte(s))
}

func wUint(w *bufio.Writer, n uint64) error {
	txt := strconv.FormatUint(n, 10)
	return wBytes(w, []byte(txt))
}

func wInt(w *bufio.Writer, n int64) error {
	txt := strconv.FormatInt(n, 10)
	return wBytes(w, []byte(txt))
}

func wFloat(w *bufio.Writer, f float64) error {
	txt := strconv.FormatFloat(f, 'f', -1, 64)
	return wBytes(w, []byte(txt))
}

func wCrlf(w *bufio.Writer) error {
	err := w.WriteByte('\r')
	if err != nil {
		return err
	}
	return w.WriteByte('\n')
}
