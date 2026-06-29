package redisc

import (
	"context"
	"fmt"
	"strings"
)

func (cli *Client) EvalScript(ctx context.Context, script string, keys []string, args []any) (any, error) {
	var sh string
	shv, ok := cli.scriptsmap.Load(script)
	if ok {
		sh = shv.(string)
	}

	if sh == "" {
		val, err := cli.Exec(ctx, "script", "load", script)
		if err != nil {
			return nil, err
		}
		sh, ok = val.(string)
		if !ok {
			return nil, fmt.Errorf("redisc: unexpected `script load` result")
		}
		cli.scriptsmap.Store(script, sh)
	}

	execargs := []any{"evalsha", sh, len(keys)}
	for _, k := range keys {
		execargs = append(execargs, k)
	}
	execargs = append(execargs, args...)

	rv, err := cli.Exec(ctx, execargs...)
	if re, ok := err.(RedisError); ok && strings.HasPrefix(re.Error(), "NOSCRIPT") {
		cli.scriptsmap.Delete(script)
		return cli.EvalScript(ctx, script, keys, args)
	}
	return rv, err
}
