package validation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateGavelContextDummy(t *testing.T) {
	ctx, err := CreateGavelContext("dummy")
	if err != nil {
		t.Fatalf("CreateGavelContext(dummy) error: %v", err)
	}
	if ctx == nil {
		t.Fatal("CreateGavelContext(dummy) returned nil")
	}
}

func TestCreateGavelContextUnknown(t *testing.T) {
	_, err := CreateGavelContext("nonexistent-agent")
	if err == nil {
		t.Error("CreateGavelContext(unknown) should return error")
	}
}

func TestGavelContextAverageScoreEmpty(t *testing.T) {
	ctx, _ := CreateGavelContext("dummy")
	impl := ctx.(*GavelContextImplementation)
	if impl.AverageScore() != 0.0 {
		t.Errorf("AverageScore() = %f, want 0.0", impl.AverageScore())
	}
}

func TestGavelContextAddResultAndAverage(t *testing.T) {
	ctx, _ := CreateGavelContext("dummy")
	impl := ctx.(*GavelContextImplementation)

	qa1 := &QAndATest{TestLabel: "t1"}
	qa2 := &QAndATest{TestLabel: "t2"}

	impl.AddResult(qa1, GavelGrade{Score: 8})
	impl.AddResult(qa2, GavelGrade{Score: 6})

	if impl.NumTests() != 2 {
		t.Errorf("NumTests() = %d, want 2", impl.NumTests())
	}
	avg := impl.AverageScore()
	if avg != 7.0 {
		t.Errorf("AverageScore() = %f, want 7.0", avg)
	}
}

func TestGavelContextReportErrorResult(t *testing.T) {
	ctx, _ := CreateGavelContext("dummy")
	impl := ctx.(*GavelContextImplementation)

	qa := &QAndATest{TestLabel: "fail-test"}
	impl.ReportErrorResult(qa, os.ErrNotExist)

	if impl.NumTests() != 1 {
		t.Errorf("NumTests() = %d, want 1", impl.NumTests())
	}
	if len(impl.Errors()) != 1 {
		t.Errorf("Errors() = %d, want 1", len(impl.Errors()))
	}
}

func TestGavelContextVersion(t *testing.T) {
	ctx, _ := CreateGavelContext("dummy")
	v, err := ctx.Version()
	if err != nil {
		t.Fatalf("Version() error: %v", err)
	}
	if v == "" {
		t.Error("Version() is empty")
	}
}

func TestGavelContextAgent(t *testing.T) {
	ctx, _ := CreateGavelContext("dummy")
	impl := ctx.(*GavelContextImplementation)
	if impl.Agent() == nil {
		t.Error("Agent() returned nil")
	}
}

func TestGavelContextSuiteAgentMetadata(t *testing.T) {
	ctx, err := CreateGavelContext("dummy")
	if err != nil {
		t.Fatalf("CreateGavelContext: %v", err)
	}
	meta := ctx.SuiteAgentMetadata()
	if meta.Agent == "" {
		t.Error("SuiteAgentMetadata().Agent is empty")
	}
	if meta.Version != "0.0.1" {
		t.Errorf("SuiteAgentMetadata().Version = %q, want 0.0.1", meta.Version)
	}
}

func TestLoadSuiteValid(t *testing.T) {
	suiteJSON := map[string]interface{}{
		"id":          "unit-test-suite",
		"description": "Suite for unit testing",
		"q-and-a": []map[string]string{
			{"label": "q1", "question": "What?", "expected": "That"},
		},
		"project-directory": []map[string]interface{}{
			{
				"label":     "d1",
				"directory": "/tmp",
				"question":  "Fix it",
				"expected":  []map[string]string{},
			},
		},
	}
	data, _ := json.MarshalIndent(suiteJSON, "", "  ")

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test-suite.json")
	os.WriteFile(path, data, 0644)

	suite, err := LoadSuite(path)
	if err != nil {
		t.Fatalf("LoadSuite() error: %v", err)
	}
	if suite.SuiteId() != "unit-test-suite" {
		t.Errorf("SuiteId() = %q", suite.SuiteId())
	}
	if suite.SuiteDescription() != "Suite for unit testing" {
		t.Errorf("SuiteDescription() = %q", suite.SuiteDescription())
	}
	if suite.TestCount() != 2 {
		t.Errorf("TestCount() = %d, want 2", suite.TestCount())
	}
	if suite.RootPath() != tmpDir {
		t.Errorf("RootPath() = %q, want %q", suite.RootPath(), tmpDir)
	}
}

func TestLoadSuiteFileNotFound(t *testing.T) {
	_, err := LoadSuite("/nonexistent/path/suite.json")
	if err == nil {
		t.Error("LoadSuite(missing file) should return error")
	}
}

func TestLoadSuiteInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "bad.json")
	os.WriteFile(path, []byte("{invalid json"), 0644)

	_, err := LoadSuite(path)
	if err == nil {
		t.Error("LoadSuite(invalid JSON) should return error")
	}
}

func TestLoadRealBasicSuite(t *testing.T) {
	suitePath := filepath.Join("..", "test", "basic-q-and-a-suite.json")
	if _, err := os.Stat(suitePath); os.IsNotExist(err) {
		t.Skipf("%s not found, skipping", suitePath)
	}
	suite, err := LoadSuite(suitePath)
	if err != nil {
		t.Fatalf("LoadSuite(basic) error: %v", err)
	}
	if suite.SuiteId() != "basic" {
		t.Errorf("SuiteId() = %q, want %q", suite.SuiteId(), "basic")
	}
	if suite.TestCount() < 1 {
		t.Errorf("TestCount() = %d, expected at least 1", suite.TestCount())
	}
}
