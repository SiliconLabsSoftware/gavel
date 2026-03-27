package agent

import "testing"

func TestGetAgentCLIInfoUnknown(t *testing.T) {
	_, err := GetAgentCLIInfo("nonexistent-agent-9999")
	if err == nil {
		t.Fatal("GetAgentCLIInfo(unknown) should error")
	}
}

func TestGetAgentCLIInfoOpenCodeEnvVars(t *testing.T) {
	info, err := GetAgentCLIInfo(OPENCODE)
	if err != nil {
		t.Fatalf("GetAgentCLIInfo(opencode): %v", err)
	}
	if len(info.EnvVars) != 3 {
		t.Fatalf("len(EnvVars) = %d, want 3", len(info.EnvVars))
	}
	names := make(map[string]bool)
	for _, ev := range info.EnvVars {
		names[ev.Name] = true
		if ev.Required {
			t.Errorf("OpenCode SILABS vars should not be marked required (setup skips when unset): %s", ev.Name)
		}
	}
	for _, want := range []string{"SILABS_LITELLM_TOKEN", "SILABS_LITELLM_SERVER", "SILABS_LITELLM_MODEL"} {
		if !names[want] {
			t.Errorf("missing env var doc %q", want)
		}
	}
}

func TestGetAgentCLIInfoDummyNoEnvVars(t *testing.T) {
	info, err := GetAgentCLIInfo(DUMMY)
	if err != nil {
		t.Fatalf("GetAgentCLIInfo(dummy): %v", err)
	}
	if len(info.EnvVars) != 0 {
		t.Errorf("dummy agent should have no EnvVars in Gavel, got %d", len(info.EnvVars))
	}
}

func TestGetAgentCLIInfoCursorCopilotAuthEnv(t *testing.T) {
	tests := []struct {
		key      string
		wantName string
	}{
		{CURSOR, "CURSOR_API_KEY"},
		{COPILOT, "COPILOT_GITHUB_TOKEN"},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			info, err := GetAgentCLIInfo(tt.key)
			if err != nil {
				t.Fatalf("GetAgentCLIInfo(%q): %v", tt.key, err)
			}
			if len(info.EnvVars) != 1 || info.EnvVars[0].Name != tt.wantName {
				t.Fatalf("EnvVars = %#v, want one entry named %q", info.EnvVars, tt.wantName)
			}
			if !info.EnvVars[0].Required {
				t.Error("expected Required = true for CLI authentication variable")
			}
		})
	}
}
