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
		val, err := cli.Exec(ctx, Command{Args: []any{"script", "load", script}})
		if err != nil {
			return nil, err
		}
		sh, ok = val.(string)
		if !ok {
			return nil, fmt.Errorf("redisc: unexpected `script load` result")
		}
		cli.scriptsmap.Store(script, sh)
	}

	evalcmd := Command{Args: []any{"evalsha", sh, len(keys)}}
	for _, k := range keys {
		evalcmd.Args = append(evalcmd.Args, k)
	}
	evalcmd.Args = append(evalcmd.Args, args...)

	rv, err := cli.Exec(ctx, evalcmd)
	if re, ok := err.(RedisError); ok && strings.HasPrefix(re.Error(), "NOSCRIPT") {
		cli.scriptsmap.Delete(script)
		return cli.EvalScript(ctx, script, keys, args)
	}
	return rv, err
}
