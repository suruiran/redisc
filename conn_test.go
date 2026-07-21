package redisc

import (
	"context"
	"fmt"
	"net"
	"os"
	"testing"
	"time"
)

func TestConn(t *testing.T) {
	fmt.Println(os.Getpid())

	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(time.Second*5))
	defer cancel()

	conn, err := _OpenConn(ctx, func(ctx context.Context) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, "tcp", os.Getenv("REDIS_ADDR"))
	}, nil)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println(conn._Exec(ctx, "info", "server"))
}

func TestEvalScript(t *testing.T) {
	fmt.Println(os.Getpid())

	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(time.Second*5))
	defer cancel()

	cli := NewClient(func(ctx context.Context) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, "tcp", os.Getenv("REDIS_ADDR"))
	}, nil)
	defer cli.Close()

	val, err := cli.EvalScript(ctx,
		`
local types = {}
for i = 1,#KEYS do
	table.insert(types, redis.call("TYPE", KEYS[i]))
end
return types`,
		[]string{"nameof:56", "nameof:49"},
		nil,
	)
	fmt.Println(val, err)
}
