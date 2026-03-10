package agent

import (
	"encoding/json"
	"testing"
)

func TestToolRegistryCreation(t *testing.T) {
	registry := NewToolRegistry()
	tools := registry.List()
	if len(tools) != 4 {
		t.Errorf("expected 4 tools, got %d", len(tools))
	}
}

func TestToolRegistryGet(t *testing.T) {
	registry := NewToolRegistry()

	toolNames := []string{"analyze_security", "analyze_bugs", "analyze_style", "search_patterns"}
	for _, name := range toolNames {
		tool, ok := registry.Get(name)
		if !ok {
			t.Errorf("expected tool %s to exist", name)
		}
		if tool.Name != name {
			t.Errorf("expected tool name %s, got %s", name, tool.Name)
		}
	}

	_, ok := registry.Get("nonexistent")
	if ok {
		t.Error("expected nonexistent tool to not be found")
	}
}

func TestToolRegistryDefinitions(t *testing.T) {
	registry := NewToolRegistry()
	defs := registry.Definitions()
	if len(defs) != 4 {
		t.Errorf("expected 4 definitions, got %d", len(defs))
	}
	for _, d := range defs {
		if d.Name == "" {
			t.Error("tool definition has empty name")
		}
		if d.Description == "" {
			t.Error("tool definition has empty description")
		}
		if d.InputSchema == nil {
			t.Error("tool definition has nil input schema")
		}
	}
}

func TestToolRegistryInfo(t *testing.T) {
	registry := NewToolRegistry()
	infos := registry.Info()
	if len(infos) != 4 {
		t.Errorf("expected 4 tool infos, got %d", len(infos))
	}
}

func TestSecurityToolExecution(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("analyze_security")

	input, _ := json.Marshal(map[string]string{
		"code": `password = "secret123"`,
	})

	result, err := tool.Execute(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal([]byte(result), &resp); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	totalCount, ok := resp["total_count"].(float64)
	if !ok || totalCount == 0 {
		t.Error("expected findings for hardcoded password")
	}
}

func TestSecurityToolEmptyInput(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("analyze_security")

	input, _ := json.Marshal(map[string]string{"code": ""})
	_, err := tool.Execute(input)
	if err == nil {
		t.Error("expected error for empty code")
	}
}

func TestSecurityToolInvalidJSON(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("analyze_security")

	_, err := tool.Execute(json.RawMessage(`{invalid`))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestBugsToolExecution(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("analyze_bugs")

	input, _ := json.Marshal(map[string]string{
		"code": `result, _ := doSomething()`,
	})

	result, err := tool.Execute(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]interface{}
	json.Unmarshal([]byte(result), &resp)
	totalCount := resp["total_count"].(float64)
	if totalCount == 0 {
		t.Error("expected findings for unchecked error")
	}
}

func TestStyleToolExecution(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("analyze_style")

	input, _ := json.Marshal(map[string]string{
		"code": `package main
func do_something() {}
`,
	})

	result, err := tool.Execute(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]interface{}
	json.Unmarshal([]byte(result), &resp)
	if resp["total_count"].(float64) == 0 {
		t.Error("expected findings for snake_case function")
	}
}

func TestSearchPatternsTool(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("search_patterns")

	input, _ := json.Marshal(map[string]string{
		"code":    "func main() {\n\tfmt.Println(\"hello\")\n}\n",
		"pattern": "fmt\\.Println",
	})

	result, err := tool.Execute(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]interface{}
	json.Unmarshal([]byte(result), &resp)
	count := resp["match_count"].(float64)
	if count != 1 {
		t.Errorf("expected 1 match, got %f", count)
	}
}

func TestSearchPatternsToolNoMatches(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("search_patterns")

	input, _ := json.Marshal(map[string]string{
		"code":    "func main() {}",
		"pattern": "nonexistent",
	})

	result, err := tool.Execute(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]interface{}
	json.Unmarshal([]byte(result), &resp)
	count := resp["match_count"].(float64)
	if count != 0 {
		t.Errorf("expected 0 matches, got %f", count)
	}
}

func TestSearchPatternsToolInvalidRegex(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("search_patterns")

	input, _ := json.Marshal(map[string]string{
		"code":    "test",
		"pattern": "[invalid",
	})

	_, err := tool.Execute(input)
	if err == nil {
		t.Error("expected error for invalid regex")
	}
}

func TestSearchPatternsToolEmptyInput(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("search_patterns")

	input, _ := json.Marshal(map[string]string{
		"code":    "",
		"pattern": "",
	})

	_, err := tool.Execute(input)
	if err == nil {
		t.Error("expected error for empty inputs")
	}
}

func TestToolToDefinition(t *testing.T) {
	registry := NewToolRegistry()
	tool, _ := registry.Get("analyze_security")
	def := tool.ToDefinition()

	if def.Name != "analyze_security" {
		t.Errorf("expected analyze_security, got %s", def.Name)
	}
	if def.Description == "" {
		t.Error("expected non-empty description")
	}
}
