/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// This file contains Cursor integrations.

const cursorSetupUrl = "https://cursor.com/install"

type CursorAgent struct {
	name            string
	configuredAgent ConfiguredAgent
}

func (c *CursorAgent) ConfiguredAgent() ConfiguredAgent {
	return c.configuredAgent
}

func (c *CursorAgent) Prompt(task string, directory string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(task, directory, f)
}

func (c *CursorAgent) infer(prompt string, workingDirectory string, f *w_go.FeedbackStyle) (string, error) {
	// We pass in --trust which automatically trusts this directory.
	cmd := exec.Command(c.configuredAgent.Binary, "--trust", "--approve-mcps", "-p", prompt)
	if workingDirectory != "" {
		cmd.Dir = workingDirectory
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), err
	}
	return string(out), nil
}

func (c *CursorAgent) Name() string {
	return c.name
}

func (c *CursorAgent) Setup(f *w_go.FeedbackStyle) error {
	return w_dev.CurlAndPipeToShell(cursorSetupUrl)
}

func (c *CursorAgent) Version() (string, error) {
	fullCmd, err := c.configuredAgent.FullPathBinary()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(fullCmd, "-v")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// cursorMcpConfig matches the structure of ~/.cursor/mcp.json
type cursorMcpConfig struct {
	McpServers map[string]cursorMcpServerEntry `json:"mcpServers"`
}

type cursorMcpServerEntry struct {
	URL     string            `json:"url"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Headers map[string]string `json:"headers,omitempty"`
}

func (c *CursorAgent) ListMcpServers() ([]*McpServer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".cursor", "mcp.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*McpServer{}, nil
		}
		return nil, err
	}
	var cfg cursorMcpConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	var out []*McpServer
	for name, entry := range cfg.McpServers {
		if entry.URL != "" {
			out = append(out, &McpServer{Name: name, Type: HTTP, Url: entry.URL, HttpHeaders: httpHeadersFromMap(entry.Headers)})
			continue
		}
		if entry.Command != "" {
			cmd := entry.Command
			if len(entry.Args) > 0 {
				cmd = cmd + " " + strings.Join(entry.Args, " ")
			}
			out = append(out, &McpServer{Name: name, Type: STDIN, Command: cmd})
		}
	}
	return out, nil
}

func (c *CursorAgent) AddMcpServer(name string, server *McpServer) error {
	key := name
	if server.Name != "" {
		key = server.Name
	}
	if key == "" {
		return fmt.Errorf("MCP server name is required")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cursorDir := filepath.Join(home, ".cursor")
	path := filepath.Join(cursorDir, "mcp.json")

	var cfg cursorMcpConfig
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return err
		}
	}
	if cfg.McpServers == nil {
		cfg.McpServers = make(map[string]cursorMcpServerEntry)
	}

	var entry cursorMcpServerEntry
	switch server.Type {
	case HTTP:
		entry = cursorMcpServerEntry{URL: server.Url, Headers: httpHeadersToMap(server.HttpHeaders)}
	case STDIN:
		entry = cursorMcpServerEntry{Command: server.Command}
	default:
		return fmt.Errorf("unsupported MCP server type: %s", server.Type)
	}
	cfg.McpServers[key] = entry

	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cursorDir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, out, 0644)
}

func cursorAgentNotes() string {
	return "Set CURSOR_API_KEY for non-interactive authentication when running through Gavel (for example in CI). Gavel forwards the current environment to the Cursor CLI. Interactive login may still be an option when working locally; see vendor documentation at the URL above."
}

func activateCursorAgent(ca ConfiguredAgent) ActiveAgent {
	x := &CursorAgent{
		name:            "Cursor",
		configuredAgent: ca,
	}
	return x
}
