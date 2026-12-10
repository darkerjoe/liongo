package service

import (
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
)

func taskID(in ddd.Input) string {
	if len(in.Args) > 0 {
		if id := dto.ValueString(in.Args[0]); id != "" {
			return id
		}
	}
	return dto.ValueString(in.Params["id"])
}
