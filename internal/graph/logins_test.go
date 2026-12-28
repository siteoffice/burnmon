package graph

import (
	"path/filepath"
	"testing"
)

// Helper names and MCP servers are also read from a second login folder.
func TestSecondLoginHelperNameAndMCP(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	write(t, filepath.Join(second, "projects", "C--w", "parent-9", "subagents", "agent-z1.meta.json"), `{"agentType":"Explore","model":"haiku"}`)
	m := NewSubagentMeta(filepath.Join(first, "projects"), filepath.Join(second, "projects"))
	if info, ok := m.Lookup("parent-9", "z1"); !ok || info.AgentType != "Explore" {
		t.Errorf("helper of the second login = %+v, %v", info, ok)
	}
	write(t, filepath.Join(first, ".claude.json"), `{"mcpServers":{"one":{"command":"uvx","args":["one-mcp"]}}}`)
	write(t, filepath.Join(second, ".claude.json"), `{"mcpServers":{"one":{"command":"uvx","args":["one-mcp"]},"two":{"command":"uvx","args":["two-mcp"]}}}`)
	c := NewMCPConfig(filepath.Join(first, ".claude.json"), filepath.Join(second, ".claude.json"))
	var names []string
	for _, s := range c.For("") {
		names = append(names, s.Name)
	}
	if len(names) != 2 || c.Err() != nil {
		t.Errorf("servers = %q, %v; want one and two, each once", names, c.Err())
	}
	// A file that cannot be read drops its own servers only, and is named.
	write(t, filepath.Join(first, ".claude.json"), `not json, and longer than before so that it is read again...........................`)
	if got := c.For(""); len(got) != 2 || c.Err() == nil {
		t.Errorf("with a bad first file: %d servers, %v; want 2 and an error", len(got), c.Err())
	}
}
