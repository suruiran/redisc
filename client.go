package redisc

import (
	"context"
	"net"
	"sync"
)

type Client struct {
	lock sync.Mutex

	authinfo *AuthInfo
	dial     func(ctx context.Context) (net.Conn, error)

	conn *Conn

	scriptsmap sync.Map
}

func NewClient(dial func(ctx context.Context) (net.Conn, error), authinfo *AuthInfo) *Client {
	return &Client{
		authinfo: authinfo,
		dial:     dial,
	}
}

func (cli *Client) Exec(ctx context.Context, args ...any) (any, error) {
	cli.lock.Lock()
	defer cli.lock.Unlock()

	var val any
	var err error
	if cli.conn == nil {
		conn, err := _OpenConn(ctx, cli.dial, cli.authinfo)
		if err != nil {
			if _, isre := err.(RedisError); !isre {
				if ctx.Err() != nil {
					return nil, err
				}
			}
			return nil, err
		}
		cli.conn = conn
	}
	val, err = cli.conn._Exec(ctx, args...)
	if err != nil {
		if _, isre := err.(RedisError); !isre {
			_ = cli.conn.Close()
			cli.conn = nil
			if ctx.Err() != nil {
				return nil, err
			}
		}
		return nil, err
	}
	return val, nil
}

func (cli *Client) Close() error {
	cli.lock.Lock()
	defer cli.lock.Unlock()
	return cli.UnsafeClose()
}

func (cli *Client) UnsafeClose() error {
	if cli.conn == nil {
		return nil
	}
	err := cli.conn.Close()
	cli.conn = nil
	return err
}
