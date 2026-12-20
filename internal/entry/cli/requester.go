// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/entry/cli/requester.go
// +----------------------------------------------------------------------

package cli

import (
	"context"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// Requester maps command-line arguments to RouteRequest.
type Requester struct {
	// ProjectAPI enables the legacy HTTP projection for -url commands.
	ProjectAPI bool
}

// Project implements core.Projector.
func (p Requester) Project(_ context.Context, raw any) (core.RouteRequest, error) {
	args, _ := raw.([]string)
	command, rest := commandFromArgs(args)
	params := parseArgs(rest)
	projected := core.RouteRequest{
		Entry:      "cli",
		Protocol:   "cli",
		Operation:  command,
		Target:     command,
		Params:     params,
		Payload:    params,
		Attributes: map[string]any{"cli.args": rest},
	}
	if p.ProjectAPI {
		// 旧 -url 命令由 CLI Entry 构造 HTTP 请求，投影交给 apientry。
		projected.Protocol = "http"
		for i, arg := range args {
			if arg == "-url" && i+1 < len(args) {
				projected.Target = strings.TrimSpace(args[i+1])
				break
			}
		}
	}
	return projected, nil
}
