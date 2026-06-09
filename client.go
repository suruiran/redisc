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

type Command struct {
	Args    []any `json:"args"`
	NoRetry bool  `json:"no_retry"`
}

func (cli *Client) Exec(ctx context.Context, cmd Command) (any, error) {
	cli.lock.Lock()
	defer cli.lock.Unlock()

	rc := 3
	if cmd.NoRetry {
		rc = 1
	}

	var val any
	var err error
	for range rc {
		if cli.conn == nil {
			conn, err := _OpenConn(ctx, cli.dial, cli.authinfo)
			if err != nil {
				if _, isre := err.(RedisError); !isre {
					if ctx.Err() != nil {
						return nil, err
					}
					continue
				}
				return nil, err
			}
			cli.conn = conn
		}
		val, err = cli.conn._Exec(ctx, cmd.Args...)
		if err != nil {
			if _, isre := err.(RedisError); !isre {
				_ = cli.conn.Close()
				cli.conn = nil
				if ctx.Err() != nil {
					return nil, err
				}
				continue
			}
			return nil, err
		}
		return val, nil
	}
	return val, err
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
