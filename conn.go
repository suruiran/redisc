package redisc

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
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
		val, err := conn._Exec(ctx, args...)
		if err != nil {
			return err
		}
		if !isok(val) {
			return fmt.Errorf("redisc: unexpected select response, %v", val)
		}
	}
	return nil
}

var ErrClosed = errors.New("redisc: closed")

func (conn *Conn) _Exec(ctx context.Context, args ...any) (any, error) {
	if conn.closed.Load() {
		return nil, ErrClosed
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

	var tdb int16 = -1
	if len(args) == 2 {
		fa, sa := args[0], args[1]
		cmd, ok := fa.(string)
		if ok && strings.ToLower(cmd) == "select" {
			if nv, err := strconv.ParseUint(strings.TrimSpace(fmt.Sprintf("%v", sa)), 10, 16); err == nil {
				tdb = int16(nv)
			}
		}
	}
	err := WriteArgs(conn.w, args)
	if err != nil {
		return nil, err
	}
	vv, err := ReadAny(conn.r)
	if isok(vv) && tdb != -1 {
		conn.db = tdb
	}
	return vv, err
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
