// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: registry tests
// +----------------------------------------------------------------------
package registry

import (
	"encoding/json"
	"testing"

	coremcp "github.com/darkerjoe/liongo/mcp"
)

func TestRegistryValidationAndSorting(t *testing.T) {
	registry := NewRegistry()
	if err := registry.RegisterTool(coremcp.Tool{}); err == nil {
		t.Fatal("empty tool should fail")
	}
	if err := registry.RegisterTool(coremcp.Tool{Name: "t", Action: "a", InputSchema: json.RawMessage("{")}); err == nil {
		t.Fatal("invalid schema should fail")
	}
	for _, name := range []string{"z", "a"} {
		if err := registry.RegisterTool(coremcp.Tool{Name: name, Action: "a", InputSchema: json.RawMessage(`{"type":"object"}`)}); err != nil {
			t.Fatalf("RegisterTool %s: %v", name, err)
		}
	}
	if err := registry.RegisterTool(coremcp.Tool{Name: "a", Action: "a"}); err == nil {
		t.Fatal("duplicate tool should fail")
	}
	if tool, ok := registry.Tool("a"); !ok || tool.Name != "a" {
		t.Fatalf("Tool(a) = %+v %v", tool, ok)
	}
	if _, ok := registry.Tool("missing"); ok {
		t.Fatal("missing tool should not resolve")
	}
	tools := registry.Tools()
	if len(tools) != 2 || tools[0].Name != "a" || tools[1].Name != "z" {
		t.Fatalf("tools not sorted: %+v", tools)
	}

	if err := registry.RegisterResource(coremcp.Resource{}); err == nil {
		t.Fatal("empty resource should fail")
	}
	if err := registry.RegisterResource(coremcp.Resource{URI: "u", Action: "a"}); err != nil {
		t.Fatalf("RegisterResource: %v", err)
	}
	if err := registry.RegisterResource(coremcp.Resource{URI: "u", Action: "a"}); err == nil {
		t.Fatal("duplicate resource should fail")
	}
	if err := registry.RegisterResource(coremcp.Resource{URI: "b", Action: "a"}); err != nil {
		t.Fatalf("RegisterResource b: %v", err)
	}
	resources := registry.Resources()
	if len(resources) != 2 || resources[0].URI != "b" || resources[1].URI != "u" {
		t.Fatalf("resources not sorted: %+v", resources)
	}

	if err := registry.RegisterPrompt(coremcp.Prompt{}); err == nil {
		t.Fatal("empty prompt should fail")
	}
	if err := registry.RegisterPrompt(coremcp.Prompt{Name: "p", Template: "t"}); err != nil {
		t.Fatalf("RegisterPrompt: %v", err)
	}
	if err := registry.RegisterPrompt(coremcp.Prompt{Name: "p", Template: "t"}); err == nil {
		t.Fatal("duplicate prompt should fail")
	}
	prompts := registry.Prompts()
	if len(prompts) != 1 || prompts[0].Name != "p" {
		t.Fatalf("prompts = %+v", prompts)
	}
}
