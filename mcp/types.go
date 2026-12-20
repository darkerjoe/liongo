// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Tool/Resource/Prompt 公共契约
// +----------------------------------------------------------------------
package mcp

import (
	"encoding/json"

	"github.com/darkerjoe/liongo/v8/core"
)

// Tool exposes one Action to MCP clients.
type Tool struct {
	Name        string
	Description string
	InputSchema json.RawMessage
	Action      string
	ReadOnly    bool
	Guards      []core.Guard
}

// Resource exposes a read-only resource to MCP clients.
type Resource struct {
	URI         string
	Name        string
	Description string
	MimeType    string
	Action      string
}

// PromptArgument describes one prompt argument.
type PromptArgument struct {
	Name        string
	Description string
	Required    bool
}

// Prompt exposes a prompt template to MCP clients.
type Prompt struct {
	Name        string
	Description string
	Arguments   []PromptArgument
	Template    string
}
