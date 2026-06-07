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

	conn, err := OpenConn(ctx, func(ctx context.Context) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, "tcp", os.Getenv("REDIS_ADDR"))
	}, nil)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println(conn.Exec(ctx, "scan", 0))
}
