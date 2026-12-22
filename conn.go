package redisc

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Conn struct {
	lock   sync.Mutex
	closed atomic.Bool

	db     int16
	name   string
	passwd string

	conn net.Conn
	r    *bufio.Reader
	w    *bufio.Writer
}

type AuthInfo struct {
	DB       int16  `json:"db"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

func _OpenConn(ctx context.Context, dial func(context.Context) (net.Conn, error), authinfo *AuthInfo) (*Conn, error) {
	conn := &Conn{}

	if authinfo != nil {
		conn.db = authinfo.DB
		conn.name = authinfo.Name
		conn.passwd = authinfo.Password
	}

	nc, err := dial(ctx)
	if err != nil {
		return nil, err
	}
	conn.conn = nc
	conn.r = bufio.NewReader(nc)
	conn.w = bufio.NewWriter(nc)

	err = conn.auth(ctx)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func (conn *Conn) auth(ctx context.Context) error {
	if conn.passwd != "" {
		var args = []any{"auth"}
		if conn.name != "" {
			args = append(args, conn.name)
		}
		args = append(args, conn.passwd)
		val, err := conn._Exec(ctx, args...)
		if err != nil {
			return err
		}
		if !isok(val) {
			return fmt.Errorf("redisc: unexpected auth response, %v", val)
		}
	}
	if conn.db != 0 {
		var args = []any{"select", conn.db}
		val, err := conn._Exec(context.WithValue(ctx, _IsAuthSelectKey, true), args...)
		if err != nil {
			return err
		}
		if !isok(val) {
			return fmt.Errorf("redisc: unexpected select response, %v", val)
		}
	}
	return nil
}

type _CtxKeyType string

var (
	ErrClosed           = errors.New("redisc: closed")
	ErrCanNotExecSelect = errors.New("redisc: prevent to exec `select`")

	_IsAuthSelectKey = (_CtxKeyType)("__IS_AUTH_SELECT__")
)

func (conn *Conn) _Exec(ctx context.Context, args ...any) (any, error) {
	if conn.closed.Load() {
		return nil, ErrClosed
	}

	if len(args) > 0 {
		cmd, ok := args[0].(string)
		if ok && strings.ToLower(cmd) == "select" && ctx.Value(_IsAuthSelectKey) == nil {
			return nil, ErrCanNotExecSelect
		}
	}

	conn.lock.Lock()
	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer func() {
		stop()
		conn.lock.Unlock()
	}()

	deadline, ok := ctx.Deadline()
	if ok {
		_ = conn.conn.SetReadDeadline(deadline)
		_ = conn.conn.SetWriteDeadline(deadline)

		defer func() {
			if conn.closed.Load() {
				return
			}
			_ = conn.conn.SetReadDeadline(time.Time{})
			_ = conn.conn.SetWriteDeadline(time.Time{})
		}()
	}

	err := WriteArgs(conn.w, args)
	if err != nil {
		return nil, err
	}
	return ReadAny(conn.r)
}

func (conn *Conn) Close() error {
	if !conn.closed.CompareAndSwap(false, true) {
		return nil
	}
	return conn.conn.Close()
}

func isok(v any) bool {
	sv, ok := v.(string)
	if !ok {
		return false
	}
	return sv == "OK"
}
