// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package benchmark

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

func quietFeedback() *w_go.FeedbackStyle {
	return &w_go.FeedbackStyle{NoEmoji: true, Quiet: true}
}

func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestCreateGavelContextUnthinking(t *testing.T) {
	ctx, err := CreateGavelContext("unthinking", 0)
	if err != nil {
		t.Fatalf("CreateGavelContext(unthinking) error: %v", err)
	}
	if ctx == nil {
		t.Fatal("CreateGavelContext(unthinking) returned nil")
	}
}

func TestCreateGavelContextUnknown(t *testing.T) {
	_, err := CreateGavelContext("nonexistent-agent", 0)
	if err == nil {
		t.Error("CreateGavelContext(unknown) should return error")
	}
}

func TestGavelContextAverageScoreEmpty(t *testing.T) {
	ctx, _ := CreateGavelContext("unthinking", 0)
	impl := ctx.(*GavelContextImplementation)
	if impl.AverageScore() != 0.0 {
		t.Errorf("AverageScore() = %f, want 0.0", impl.AverageScore())
	}
}

func TestGavelContextAddResultAndAverage(t *testing.T) {
	ctx, _ := CreateGavelContext("unthinking", 0)
	impl := ctx.(*GavelContextImplementation)

	qa1 := &BenchmarkQAndA{TestLabel: "t1"}
	qa2 := &BenchmarkQAndA{TestLabel: "t2"}

	impl.ReportSuccessfulResult(qa1, GavelGrade{Score: 8})
	impl.ReportSuccessfulResult(qa2, GavelGrade{Score: 6})

	if impl.NumBenchmarks() != 2 {
		t.Errorf("NumTests() = %d, want 2", impl.NumBenchmarks())
	}
	avg := impl.AverageScore()
	if avg != 7.0 {
		t.Errorf("AverageScore() = %f, want 7.0", avg)
	}
}

func TestGavelContextReportErrorResult(t *testing.T) {
	ctx, _ := CreateGavelContext("unthinking", 0)
	impl := ctx.(*GavelContextImplementation)

	qa := &BenchmarkQAndA{TestLabel: "fail-test"}
	impl.ReportErrorResult(qa, os.ErrNotExist)

	if impl.NumBenchmarks() != 1 {
		t.Errorf("NumTests() = %d, want 1", impl.NumBenchmarks())
	}
	if len(impl.Errors()) != 1 {
		t.Errorf("Errors() = %d, want 1", len(impl.Errors()))
	}
	if impl.Errors()[0] != "Test fail-test: file does not exist" {
		t.Errorf("Errors()[0] = %q", impl.Errors()[0])
	}
}

type emptyMessageError struct{}

func (emptyMessageError) Error() string { return "" }

func TestFormatErrorEmptyMessage(t *testing.T) {
	msg := formatError(emptyMessageError{})
	if msg == "" {
		t.Fatal("formatError() returned empty string for error with empty message")
	}
	if !containsSubstring(msg, "emptyMessageError") {
		t.Errorf("formatError() = %q, want error type in message", msg)
	}
}

func TestFormatBenchmarkErrorUnlabeled(t *testing.T) {
	msg := formatBenchmarkError("", os.ErrNotExist)
	if !containsSubstring(msg, "(unlabeled)") {
		t.Errorf("formatBenchmarkError() = %q, want unlabeled placeholder", msg)
	}
}

func TestEnrichAgentErrorIncludesOutput(t *testing.T) {
	err := enrichAgentError(fmt.Errorf("exit status 1"), stubAgentResponse{response: "auth token missing"})
	if err == nil {
		t.Fatal("enrichAgentError() returned nil")
	}
	msg := err.Error()
	if !containsSubstring(msg, "exit status 1") {
		t.Errorf("error = %q, want exit status", msg)
	}
	if !containsSubstring(msg, "auth token missing") {
		t.Errorf("error = %q, want agent output", msg)
	}
}

type stubAgentResponse struct {
	response string
}

func (r stubAgentResponse) Response() string { return r.response }

func (r stubAgentResponse) Statistics() ai_agent.AgentStatistics { return nil }

func TestGavelContextVersion(t *testing.T) {
	ctx, _ := CreateGavelContext("unthinking", 0)
	v, err := ctx.Version()
	if err != nil {
		t.Fatalf("Version() error: %v", err)
	}
	if v == "" {
		t.Error("Version() is empty")
	}
}

func TestGavelContextAgentSessionReuseSkipsFirstBenchmark(t *testing.T) {
	ctx, _ := CreateGavelContext("unthinking", 0)
	impl := ctx.(*GavelContextImplementation)
	impl.SetAgentSessionReuse(true)

	if impl.AgentSessionReuse() {
		t.Error("AgentSessionReuse() = true before any benchmark, want false")
	}
	impl.markBenchmarkExecuted()
	if !impl.AgentSessionReuse() {
		t.Error("AgentSessionReuse() = false after first benchmark, want true")
	}
}

func TestGavelContextAgentSessionReuseDisabled(t *testing.T) {
	ctx, _ := CreateGavelContext("unthinking", 0)
	impl := ctx.(*GavelContextImplementation)
	impl.SetAgentSessionReuse(false)
	impl.markBenchmarkExecuted()
	if impl.AgentSessionReuse() {
		t.Error("AgentSessionReuse() = true when reuse_session is false")
	}
}

func TestPromptOptsForAgentStepSkipsContinueOnFirstBenchmark(t *testing.T) {
	ctx, _ := CreateGavelContext("unthinking", 0)
	impl := ctx.(*GavelContextImplementation)
	impl.SetAgentSessionReuse(true)
	f := quietFeedback()

	opts := promptOptsForAgentStep("/tmp", ctx, f)
	if opts.ContinueSession {
		t.Error("first benchmark prompt should not continue session")
	}

	impl.markBenchmarkExecuted()
	opts = promptOptsForAgentStep("/tmp", ctx, f)
	if !opts.ContinueSession {
		t.Error("second benchmark prompt should continue session")
	}
}

func TestPrepareAgentSuiteSharePathUsesSuiteID(t *testing.T) {
	suite := &RawJsonSuite{Id: "Basic Q&A Suite"}

	path, err := prepareAgentSuiteSharePath("./test/basic-q-and-a-suite.json", suite)
	if err != nil {
		t.Fatalf("prepareAgentSuiteSharePath() error: %v", err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error: %v", err)
	}
	expected := filepath.Join(wd, "agent-logs", runtime.GOOS, "basic-q-a-suite")
	if path != expected {
		t.Fatalf("prepareAgentSuiteSharePath() = %q, want %q", path, expected)
	}
}

func TestPrepareAgentSuiteSharePathFallsBackToFilename(t *testing.T) {
	suite := &RawJsonSuite{}

	path, err := prepareAgentSuiteSharePath("./test/My Weird Suite.json", suite)
	if err != nil {
		t.Fatalf("prepareAgentSuiteSharePath() error: %v", err)
	}
	if !filepath.IsAbs(path) {
		t.Fatalf("expected absolute share path, got %q", path)
	}
	if filepath.Base(filepath.FromSlash(path)) != "my-weird-suite" {
		t.Fatalf("unexpected share filename: %q", path)
	}
}

func TestApplyPromptOptionsAddsAgentSharePath(t *testing.T) {
	ctx, err := CreateGavelContext("unthinking", 0)
	if err != nil {
		t.Fatalf("CreateGavelContext(unthinking): %v", err)
	}
	impl := ctx.(*GavelContextImplementation)
	impl.setSuiteAgentSharePath("./agent-logs/darwin/basic-suite")

	opts := impl.applyPromptOptions(ai_agent.PromptOpts(quietFeedback()))
	if opts.SharePath != "./agent-logs/darwin/basic-suite-prompt-001" {
		t.Fatalf("SharePath = %q", opts.SharePath)
	}
}

func TestApplyPromptOptionsUsesDistinctAgentSharePathsPerPrompt(t *testing.T) {
	ctx, err := CreateGavelContext("unthinking", 0)
	if err != nil {
		t.Fatalf("CreateGavelContext(unthinking): %v", err)
	}
	impl := ctx.(*GavelContextImplementation)
	impl.setSuiteAgentSharePath("./agent-logs/darwin/basic-suite")

	opts1 := impl.applyPromptOptions(ai_agent.PromptOpts(quietFeedback()))
	opts2 := impl.applyPromptOptions(ai_agent.PromptOpts(quietFeedback()))
	if opts1.SharePath == opts2.SharePath {
		t.Fatalf("expected distinct SharePath values, got %q", opts1.SharePath)
	}
	if opts2.SharePath != "./agent-logs/darwin/basic-suite-prompt-002" {
		t.Fatalf("second SharePath = %q", opts2.SharePath)
	}
}

func TestApplyPromptOptionsLeavesExistingAgentSharePathAlone(t *testing.T) {
	ctx, err := CreateGavelContext("unthinking", 0)
	if err != nil {
		t.Fatalf("CreateGavelContext(unthinking): %v", err)
	}
	impl := ctx.(*GavelContextImplementation)
	impl.setSuiteAgentSharePath("./agent-logs/darwin/basic-suite")

	opts := ai_agent.PromptOpts(quietFeedback())
	opts.SharePath = "./custom-share-path"
	opts = impl.applyPromptOptions(opts)
	if opts.SharePath != "./custom-share-path" {
		t.Fatalf("SharePath = %q, want custom value", opts.SharePath)
	}
}

func TestGavelContextAgent(t *testing.T) {
	ctx, _ := CreateGavelContext("unthinking", 0)
	impl := ctx.(*GavelContextImplementation)
	if impl.Agent() == nil {
		t.Error("Agent() returned nil")
	}
}

func TestGavelContextSuiteAgentMetadata(t *testing.T) {
	ctx, err := CreateGavelContext("unthinking", 0)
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
		"id":            "unit-test-suite",
		"description":   "Suite for unit testing",
		"reuse_session": true,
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
	if !suite.ReuseSession() {
		t.Error("ReuseSession() = false, want true")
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
	if suite.SuiteId() != "basic-q-and-a" {
		t.Errorf("SuiteId() = %q, want %q", suite.SuiteId(), "basic-q-and-a")
	}
	if !suite.ReuseSession() {
		t.Error("ReuseSession() = false, want true for basic-q-and-a-suite.json")
	}
	if suite.TestCount() < 1 {
		t.Errorf("TestCount() = %d, expected at least 1", suite.TestCount())
	}
}

func TestRawJsonSuiteBasicFields(t *testing.T) {
	suite := &RawJsonSuite{
		Root:              "/some/path",
		Id:                "test-suite-1",
		Description:       "A test suite for testing",
		ReuseSessionValue: true,
	}
	if suite.RootPath() != "/some/path" {
		t.Errorf("RootPath() = %q, want %q", suite.RootPath(), "/some/path")
	}
	if suite.SuiteId() != "test-suite-1" {
		t.Errorf("SuiteId() = %q, want %q", suite.SuiteId(), "test-suite-1")
	}
	if suite.SuiteDescription() != "A test suite for testing" {
		t.Errorf("SuiteDescription() = %q", suite.SuiteDescription())
	}
	if !suite.ReuseSession() {
		t.Error("ReuseSession() = false, want true")
	}
}

func TestRawJsonSuiteReuseSessionDefaultFalse(t *testing.T) {
	suite := &RawJsonSuite{}
	if suite.ReuseSession() {
		t.Error("ReuseSession() = true on empty suite, want false")
	}
}

func TestRawJsonSuiteTestCount(t *testing.T) {
	suite := &RawJsonSuite{
		QATests: []BenchmarkQAndA{
			{TestLabel: "q1"},
			{TestLabel: "q2"},
		},
		DirTest: []BenchmarkProjectDirectory{
			{TestLabel: "d1"},
		},
	}
	if suite.TestCount() != 3 {
		t.Errorf("TestCount() = %d, want 3", suite.TestCount())
	}
}

func TestRawJsonSuiteTestCountEmpty(t *testing.T) {
	suite := &RawJsonSuite{}
	if suite.TestCount() != 0 {
		t.Errorf("TestCount() = %d, want 0", suite.TestCount())
	}
}

func TestRawJsonSuiteTests(t *testing.T) {
	suite := &RawJsonSuite{
		QATests: []BenchmarkQAndA{
			{TestLabel: "qa-1", TestPrompt: "Q?", ExpectedOutput: "A"},
		},
		DirTest: []BenchmarkProjectDirectory{
			{TestLabel: "dir-1", Directory: "/tmp", TestPrompt: "fix it"},
		},
	}
	tests := suite.Benchmarks()
	if len(tests) != 2 {
		t.Fatalf("Tests() returned %d, want 2", len(tests))
	}
	if tests[0].Label() != "qa-1" {
		t.Errorf("first test label = %q, want %q", tests[0].Label(), "qa-1")
	}
	if tests[1].Label() != "dir-1" {
		t.Errorf("second test label = %q, want %q", tests[1].Label(), "dir-1")
	}
}

func TestRawJsonSuiteTestsEmpty(t *testing.T) {
	suite := &RawJsonSuite{}
	tests := suite.Benchmarks()
	if len(tests) != 0 {
		t.Errorf("Tests() returned %d, want 0", len(tests))
	}
}

func TestRawJsonSuiteTestOrder(t *testing.T) {
	suite := &RawJsonSuite{
		QATests: []BenchmarkQAndA{
			{TestLabel: "qa-1"},
			{TestLabel: "qa-2"},
		},
		DirTest: []BenchmarkProjectDirectory{
			{TestLabel: "dir-1"},
		},
	}
	tests := suite.Benchmarks()
	if len(tests) != 3 {
		t.Fatalf("Tests() returned %d, want 3", len(tests))
	}
	if tests[0].Label() != "qa-1" {
		t.Errorf("tests[0] = %q, want qa-1", tests[0].Label())
	}
	if tests[1].Label() != "qa-2" {
		t.Errorf("tests[1] = %q, want qa-2", tests[1].Label())
	}
	if tests[2].Label() != "dir-1" {
		t.Errorf("tests[2] = %q, want dir-1", tests[2].Label())
	}
}

func TestGetGradeValidScores(t *testing.T) {
	for score := 1; score <= 10; score++ {
		grade, err := GetGrade(score)
		if err != nil {
			t.Errorf("GetGrade(%d) error: %v", score, err)
			continue
		}
		if grade.Score != score {
			t.Errorf("GetGrade(%d).Score = %d", score, grade.Score)
		}
		if grade.Description == "" {
			t.Errorf("GetGrade(%d).Description is empty", score)
		}
	}
}

func TestGetGradeInvalidScores(t *testing.T) {
	for _, score := range []int{0, -1, 11, 100, -100} {
		_, err := GetGrade(score)
		if err == nil {
			t.Errorf("GetGrade(%d) should return error", score)
		}
	}
}

func TestGradeDescriptionsUnique(t *testing.T) {
	seen := make(map[string]int)
	for score := 1; score <= 10; score++ {
		grade, _ := GetGrade(score)
		if prev, ok := seen[grade.Description]; ok {
			t.Errorf("scores %d and %d have the same description: %q", prev, score, grade.Description)
		}
		seen[grade.Description] = score
	}
}

func TestNewSuiteResult(t *testing.T) {
	now := time.Date(2026, 3, 13, 10, 30, 0, 0, time.UTC)
	sr := NewSuiteResult("suite-42", now, SuiteAgentInfo{Agent: "test-agent", Version: "0.1", Model: "test-model"})
	if sr.SuiteId != "suite-42" {
		t.Errorf("SuiteId = %q, want %q", sr.SuiteId, "suite-42")
	}
	if sr.ExecutionTime != now.Format(time.RFC3339) {
		t.Errorf("ExecutionTime = %q, want %q", sr.ExecutionTime, now.Format(time.RFC3339))
	}
	if len(sr.Benchmarks) != 0 {
		t.Errorf("Tests should be empty initially, got %d", len(sr.Benchmarks))
	}
}

// Create AiBenchmarkResultMock
type AiBenchmarkResultMock struct {
	grade GavelGrade
	stats ai_agent.AgentStatistics
}
type AgentStatisticsMock struct {
	duration time.Duration
	grade    GavelGrade
	stats    ai_agent.AgentStatistics
}

func (m *AiBenchmarkResultMock) Grade() GavelGrade {
	return m.grade

}

func (m AgentStatisticsMock) CostUsd() float64 {
	return 0.0
}

func (m AgentStatisticsMock) Duration() time.Duration {
	return m.duration
}

func (m AgentStatisticsMock) InputTokens() int {
	return 0
}

func (m AgentStatisticsMock) OutputTokens() int {
	return 0
}

func (m AgentStatisticsMock) CacheReadTokens() int {
	return 0
}

func (m AgentStatisticsMock) CacheWriteTokens() int {
	return 0
}

func (m *AiBenchmarkResultMock) Statistics() ai_agent.AgentStatistics {
	if m.stats != nil {
		return m.stats
	}
	return AgentStatisticsMock{}
}

func TestRecordTestResult(t *testing.T) {
	sr := NewSuiteResult("s", time.Now(), SuiteAgentInfo{Agent: "test-agent", Version: "0.1", Model: "test-model"})
	grade := GavelGrade{Score: 8, Description: "Excellent"}
	sr.RecordBenchmarkResult("test-1", &AiBenchmarkResultMock{grade: grade, stats: AgentStatisticsMock{duration: 2 * time.Second}})

	if len(sr.Benchmarks) != 1 {
		t.Fatalf("expected 1 test, got %d", len(sr.Benchmarks))
	}
	rec := sr.Benchmarks[0]
	if rec.Label != "test-1" {
		t.Errorf("Label = %q", rec.Label)
	}
	if rec.Grade != 8 {
		t.Errorf("Grade = %d, want 8", rec.Grade)
	}
	if rec.GradeDescription != "Excellent" {
		t.Errorf("GradeDescription = %q", rec.GradeDescription)
	}
	if rec.Error != "" {
		t.Errorf("Error should be empty, got %q", rec.Error)
	}
}

func TestRecordTestError(t *testing.T) {
	sr := NewSuiteResult("s", time.Now(), SuiteAgentInfo{Agent: "test-agent", Version: "0.1", Model: "test-model"})
	sr.RecordBenchmarkError("test-err", os.ErrNotExist)

	if len(sr.Benchmarks) != 1 {
		t.Fatalf("expected 1 test, got %d", len(sr.Benchmarks))
	}
	rec := sr.Benchmarks[0]
	if rec.Label != "test-err" {
		t.Errorf("Label = %q", rec.Label)
	}
	if rec.Grade != 0 {
		t.Errorf("Grade = %d, want 0", rec.Grade)
	}
	if rec.Error == "" {
		t.Error("Error should be non-empty")
	}
}

func TestWriteToFileAvoidsCollision(t *testing.T) {
	tmpDir := t.TempDir()
	start := time.Date(2026, 6, 10, 17, 10, 30, 0, time.UTC)
	agent := SuiteAgentInfo{Agent: "test-agent", Version: "0.1", Model: "test-model"}

	sr1 := NewSuiteResult("suite-a", start, agent)
	sr1.Finalize(0, 0)
	path1, err := sr1.WriteToFile(tmpDir)
	if err != nil {
		t.Fatalf("WriteToFile() first write error: %v", err)
	}

	sr2 := NewSuiteResult("suite-b", start, agent)
	sr2.Finalize(0, 0)
	path2, err := sr2.WriteToFile(tmpDir)
	if err != nil {
		t.Fatalf("WriteToFile() second write error: %v", err)
	}

	if path1 == path2 {
		t.Fatalf("expected distinct result paths, both wrote to %q", path1)
	}
	if filepath.Base(path1) != "gavel_result_20260610_1710.json" {
		t.Errorf("path1 base = %q", filepath.Base(path1))
	}
	if filepath.Base(path2) != "gavel_result_20260610_1710-2.json" {
		t.Errorf("path2 base = %q", filepath.Base(path2))
	}
}

func TestWriteToFileCreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	nested := filepath.Join(tmpDir, "nested", "deep")
	sr := NewSuiteResult(
		"dir-create",
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		SuiteAgentInfo{Agent: "test-agent", Version: "0.1", Model: "test-model"},
	)
	sr.Finalize(0, 0)
	_, err := sr.WriteToFile(nested)
	if err != nil {
		t.Fatalf("WriteToFile() error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(nested, "result")); os.IsNotExist(err) {
		t.Error("result directory was not created")
	}
}

func TestBenchmarkQAndAAccessors(t *testing.T) {
	test := &BenchmarkQAndA{
		TestLabel:      "capital-test",
		TestPrompt:     "What is the capital of France?",
		ExpectedOutput: "Paris",
	}
	if test.Label() != "capital-test" {
		t.Errorf("Label() = %q", test.Label())
	}
	if test.Prompt() != "What is the capital of France?" {
		t.Errorf("Prompt() = %q", test.Prompt())
	}
	if test.ExpectedAnswer() != "Paris" {
		t.Errorf("ExpectedAnswer() = %q", test.ExpectedAnswer())
	}
}

func TestBenchmarkQAndAResultGrade(t *testing.T) {
	grade := GavelGrade{Score: 7, Description: "Very good"}
	result := &BenchmarkQAndAResult{
		ObtainedAnswer: "Paris",
		ObtainedGrade:  grade,
	}
	if result.Grade().Score != 7 {
		t.Errorf("Grade().Score = %d, want 7", result.Grade().Score)
	}
	if result.Grade().Description != "Very good" {
		t.Errorf("Grade().Description = %q", result.Grade().Description)
	}
}

func TestCreateScoringDescriptionPrompt(t *testing.T) {
	prompt := createScoringDescriptionPrompt()
	if prompt == "" {
		t.Fatal("createScoringDescriptionPrompt() returned empty string")
	}
	if !containsSubstring(prompt, gradingOnlyConstraints) {
		t.Error("prompt missing grading-only constraints")
	}
	for score := 1; score <= 10; score++ {
		grade, _ := GetGrade(score)
		if !containsSubstring(prompt, grade.Description) {
			t.Errorf("prompt missing description for score %d: %q", score, grade.Description)
		}
	}
}

func TestCreateProjectDirectoryScoringDescriptionPrompt(t *testing.T) {
	prompt := createProjectDirectoryScoringDescriptionPrompt()
	if prompt == "" {
		t.Fatal("createProjectDirectoryScoringDescriptionPrompt() returned empty string")
	}
	if !containsSubstring(prompt, gradingOnlyConstraints) {
		t.Error("prompt missing grading-only constraints")
	}
	for score := 1; score <= 10; score++ {
		grade, _ := GetGrade(score)
		if !containsSubstring(prompt, grade.Description) {
			t.Errorf("prompt missing description for score %d: %q", score, grade.Description)
		}
	}
}

func TestBenchmarkQAndARunWithUnthinking(t *testing.T) {
	ctx, err := CreateGavelContext("unthinking", 0)
	if err != nil {
		t.Fatalf("CreateGavelContext error: %v", err)
	}
	test := &BenchmarkQAndA{
		TestLabel:      "unthinking-run",
		TestPrompt:     "What is 2+2?",
		ExpectedOutput: "4",
	}
	f := quietFeedback()
	result, err := test.ExecuteBenchmark(ctx, "/tmp", f)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result == nil {
		t.Fatal("Run() returned nil result")
	}
	grade := result.Grade()
	if grade.Score < 1 || grade.Score > 10 {
		t.Errorf("grade score out of range: %d", grade.Score)
	}
}

func TestBenchmarkProjectDirectoryAccessors(t *testing.T) {
	test := &BenchmarkProjectDirectory{
		TestLabel:  "fix-hello",
		Directory:  "/tmp/hello",
		TestPrompt: "Fix the code",
	}
	if test.Label() != "fix-hello" {
		t.Errorf("Label() = %q", test.Label())
	}
	if test.Prompt() != "Fix the code" {
		t.Errorf("Prompt() = %q", test.Prompt())
	}
	if test.ExpectedAnswer() != "" {
		t.Errorf("ExpectedAnswer() = %q, want empty", test.ExpectedAnswer())
	}
}

func TestBenchmarkProjectDirectoryResultGrade(t *testing.T) {
	result := &BenchmarkProjectDirectoryResult{
		ObtainedGrade: GavelGrade{Score: 10, Description: "Perfect"},
	}
	if result.Grade().Score != 10 {
		t.Errorf("Grade().Score = %d, want 10", result.Grade().Score)
	}
}

func TestBenchmarkProjectDirectoryRunWithUnthinking(t *testing.T) {
	ctx, err := CreateGavelContext("unthinking", 0)
	if err != nil {
		t.Fatalf("CreateGavelContext error: %v", err)
	}
	test := &BenchmarkProjectDirectory{
		TestLabel:  "unthinking-dir-test",
		Directory:  "/tmp",
		TestPrompt: "Do something useful",
	}
	f := quietFeedback()
	result, err := test.ExecuteBenchmark(ctx, test.Directory, f)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result == nil {
		t.Fatal("Run() returned nil result")
	}
	if result.Grade().Score != 10 {
		t.Errorf("Grade().Score = %d, want 10 (unthinking always succeeds)", result.Grade().Score)
	}
}

func TestBenchmarkProjectDirectoryRejectsEmptyExpectedFile(t *testing.T) {
	ctx, err := CreateGavelContext("unthinking", 0)
	if err != nil {
		t.Fatalf("CreateGavelContext error: %v", err)
	}
	test := &BenchmarkProjectDirectory{
		TestLabel:  "invalid-dir-test",
		Directory:  "/tmp",
		TestPrompt: "Do something useful",
		ExpectedResult: []BenchmarkProjectDirectoryExpectations{
			{File: "", Changes: "Something should change"},
		},
	}
	_, err = test.ExecuteBenchmark(ctx, test.Directory, quietFeedback())
	if err == nil {
		t.Fatal("ExecuteBenchmark() should reject empty expected file")
	}
	if !strings.Contains(err.Error(), `expected[0].file is required`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseRawAssertionFileExists(t *testing.T) {
	a, err := parseRawAssertion(RawAssertion{
		Type:  "file-exists",
		Label: "source file",
		File:  "hello/main.c",
	})
	if err != nil {
		t.Fatalf("parseRawAssertion() error: %v", err)
	}
	if a.Label() != "source file" {
		t.Errorf("Label() = %q", a.Label())
	}
	if a.Type() != "file-exists" {
		t.Errorf("Type() = %q", a.Type())
	}
}

func TestParseRawAssertionUnknownType(t *testing.T) {
	_, err := parseRawAssertion(RawAssertion{Type: "magic-spell", Label: "x"})
	if err == nil {
		t.Error("parseRawAssertion(unknown type) should return error")
	}
}

func TestParseRawAssertionMissingFile(t *testing.T) {
	_, err := parseRawAssertion(RawAssertion{Type: "file-exists", Label: "x"})
	if err == nil {
		t.Error("parseRawAssertion(file-exists without file) should return error")
	}
}

func TestAssertionFileExistsPass(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "exists.txt")
	if err := os.WriteFile(path, []byte("ok"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &AssertionFileExists{TestLabel: "present", FilePath: "exists.txt"}
	result := a.Execute(tmpDir, quietFeedback())
	if !result.Passed() {
		t.Errorf("Passed() = false, message = %q", result.Message())
	}
	if result.ExecutionError() != nil {
		t.Errorf("ExecutionError() = %v", result.ExecutionError())
	}
}

func TestAssertionFileExistsFail(t *testing.T) {
	tmpDir := t.TempDir()
	a := &AssertionFileExists{TestLabel: "missing", FilePath: "nope.txt"}
	result := a.Execute(tmpDir, quietFeedback())
	if result.Passed() {
		t.Error("Passed() = true for missing file")
	}
}

func TestAssertionFileExistsDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmpDir, "subdir"), 0755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	a := &AssertionFileExists{TestLabel: "dir-not-file", FilePath: "subdir"}
	result := a.Execute(tmpDir, quietFeedback())
	if result.Passed() {
		t.Error("Passed() = true when path is a directory")
	}
}

func TestRawJsonSuiteAssertions(t *testing.T) {
	suite := &RawJsonSuite{
		AssertionTests: []RawAssertion{
			{Type: "file-exists", Label: "a1", File: "foo.c"},
		},
	}
	if suite.AssertionCount() != 1 {
		t.Errorf("AssertionCount() = %d, want 1", suite.AssertionCount())
	}
	assertions, err := suite.Assertions()
	if err != nil {
		t.Fatalf("Assertions() error: %v", err)
	}
	if len(assertions) != 1 {
		t.Fatalf("Assertions() returned %d, want 1", len(assertions))
	}
}

func TestRecordAssertionResult(t *testing.T) {
	sr := NewSuiteResult("s", time.Now(), SuiteAgentInfo{Agent: "test-agent", Version: "0.1"})
	a := &AssertionFileExists{TestLabel: "file-check", FilePath: "x.c"}
	result := &assertionEvalResult{passed: true, message: "file exists: x.c"}
	sr.RecordAssertionResult(a, result)

	if len(sr.Assertions) != 1 {
		t.Fatalf("expected 1 assertion record, got %d", len(sr.Assertions))
	}
	rec := sr.Assertions[0]
	if !rec.Passed || rec.Label != "file-check" || rec.Type != "file-exists" {
		t.Errorf("record = %+v", rec)
	}
	if sr.Summary.AssertionSummary.Total != 1 || sr.Summary.AssertionSummary.Passed != 1 {
		t.Errorf("summary = %+v", sr.Summary.AssertionSummary)
	}
}

func TestLoadSuiteWithAssertions(t *testing.T) {
	suiteJSON := map[string]interface{}{
		"id": "assertion-suite",
		"assertions": []map[string]string{
			{"type": "file-exists", "label": "readme", "file": "README.md"},
		},
	}
	data, _ := json.MarshalIndent(suiteJSON, "", "  ")
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "suite.json")
	os.WriteFile(path, data, 0644)

	suite, err := LoadSuite(path)
	if err != nil {
		t.Fatalf("LoadSuite() error: %v", err)
	}
	if suite.AssertionCount() != 1 {
		t.Errorf("AssertionCount() = %d, want 1", suite.AssertionCount())
	}
	assertions, err := suite.Assertions()
	if err != nil {
		t.Fatalf("Assertions() error: %v", err)
	}
	if len(assertions) != 1 {
		t.Fatalf("Assertions() returned %d, want 1", len(assertions))
	}
}

func TestParseRawAssertionExecuteSuccess(t *testing.T) {
	a, err := parseRawAssertion(RawAssertion{
		Type:      "execute-success",
		Label:     "build",
		Directory: "hello",
		Command:   "make hello-world",
	})
	if err != nil {
		t.Fatalf("parseRawAssertion() error: %v", err)
	}
	if a.Type() != "execute-success" {
		t.Errorf("Type() = %q", a.Type())
	}
}

func TestParseRawAssertionExecuteSuccessMissingFields(t *testing.T) {
	_, err := parseRawAssertion(RawAssertion{Type: "execute-success", Label: "x", Command: "true"})
	if err == nil {
		t.Error("expected error for missing directory")
	}
	_, err = parseRawAssertion(RawAssertion{Type: "execute-success", Label: "x", Directory: "d"})
	if err == nil {
		t.Error("expected error for missing command")
	}
}

func TestAssertionExecuteSuccessPass(t *testing.T) {
	tmpDir := t.TempDir()
	workDir := filepath.Join(tmpDir, "proj")
	if err := os.Mkdir(workDir, 0755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "marker"), []byte("ok"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	a := &AssertionExecuteSuccess{TestLabel: "check", Directory: "proj", Command: "test -f marker"}
	result := a.Execute(tmpDir, quietFeedback())
	if !result.Passed() {
		t.Errorf("Passed() = false, message = %q, err = %v", result.Message(), result.ExecutionError())
	}
}

func TestAssertionExecuteSuccessFail(t *testing.T) {
	tmpDir := t.TempDir()
	workDir := filepath.Join(tmpDir, "proj")
	if err := os.Mkdir(workDir, 0755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}

	a := &AssertionExecuteSuccess{TestLabel: "fail", Directory: "proj", Command: "false"}
	result := a.Execute(tmpDir, quietFeedback())
	if result.Passed() {
		t.Error("Passed() = true for failing command")
	}
}

func TestAssertionExecuteSuccessMissingDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	a := &AssertionExecuteSuccess{TestLabel: "missing", Directory: "nope", Command: "true"}
	result := a.Execute(tmpDir, quietFeedback())
	if result.Passed() {
		t.Error("Passed() = true for missing directory")
	}
}

func TestParseFinalScoreFromResponse(t *testing.T) {
	tests := []struct {
		name     string
		response string
		want     int
		wantErr  bool
	}{
		{
			name:     "plain format",
			response: "Some explanation.\nFINAL SCORE: 9",
			want:     9,
		},
		{
			name:     "markdown bold",
			response: "Some explanation.\n**FINAL SCORE: 9**",
			want:     9,
		},
		{
			name:     "bold score only",
			response: "Some explanation.\nFINAL SCORE: **9**",
			want:     9,
		},
		{
			name:     "score on earlier line ignored",
			response: "FINAL SCORE: 3\nMore text.\nFINAL SCORE: 8",
			want:     8,
		},
		{
			name:     "missing score",
			response: "No score here.",
			wantErr:  true,
		},
		{
			name:     "out of range",
			response: "FINAL SCORE: 11",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseFinalScoreFromResponse(tt.response)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseFinalScoreFromResponse() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseFinalScoreFromResponse() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("parseFinalScoreFromResponse() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseRawAssertionFileContains(t *testing.T) {
	a, err := parseRawAssertion(RawAssertion{
		Type:     "file-contains",
		Label:    "ni-invoked",
		File:     "$NI_INVOCATION_LOG",
		Contains: "network-intelligence-cli",
	})
	if err != nil {
		t.Fatalf("parseRawAssertion() error: %v", err)
	}
	if a.Type() != "file-contains" {
		t.Errorf("Type() = %q", a.Type())
	}
	fc, ok := a.(*AssertionFileContains)
	if !ok {
		t.Fatalf("expected *AssertionFileContains, got %T", a)
	}
	if fc.Contains != "network-intelligence-cli" || fc.Absent {
		t.Errorf("unexpected fields: %+v", fc)
	}
}

func TestParseRawAssertionFileContainsRegex(t *testing.T) {
	a, err := parseRawAssertion(RawAssertion{
		Type:  "file-contains",
		Label: "regex",
		File:  "log.txt",
		Regex: "network-intelligence-cli (ask|decode)",
	})
	if err != nil {
		t.Fatalf("parseRawAssertion() error: %v", err)
	}
	fc := a.(*AssertionFileContains)
	if fc.Regex == "" || fc.Contains != "" {
		t.Errorf("unexpected fields: %+v", fc)
	}
}

func TestParseRawAssertionFileContainsValidation(t *testing.T) {
	_, err := parseRawAssertion(RawAssertion{Type: "file-contains", Label: "x", Contains: "a"})
	if err == nil {
		t.Error("expected error for missing file")
	}
	_, err = parseRawAssertion(RawAssertion{Type: "file-contains", Label: "x", File: "f"})
	if err == nil {
		t.Error("expected error when neither contains nor regex is set")
	}
	_, err = parseRawAssertion(RawAssertion{
		Type: "file-contains", Label: "x", File: "f", Contains: "a", Regex: "b",
	})
	if err == nil {
		t.Error("expected error when both contains and regex are set")
	}
	_, err = parseRawAssertion(RawAssertion{
		Type: "file-contains", Label: "x", File: "f", Regex: "(",
	})
	if err == nil {
		t.Error("expected error for invalid regex")
	}
}

func TestAssertionFileContainsSubstringHit(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "invocations.log")
	if err := os.WriteFile(path, []byte("network-intelligence-cli ask -f cap.pcapng\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &AssertionFileContains{
		TestLabel: "hit",
		FilePath:  "invocations.log",
		Contains:  "network-intelligence-cli",
	}
	result := a.Execute(tmpDir, quietFeedback())
	if !result.Passed() {
		t.Errorf("Passed() = false, message = %q", result.Message())
	}
}

func TestAssertionFileContainsSubstringMiss(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "invocations.log")
	if err := os.WriteFile(path, []byte("unrelated\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &AssertionFileContains{
		TestLabel: "miss",
		FilePath:  "invocations.log",
		Contains:  "network-intelligence-cli",
	}
	result := a.Execute(tmpDir, quietFeedback())
	if result.Passed() {
		t.Error("Passed() = true for missing substring")
	}
}

func TestAssertionFileContainsRegexHit(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "invocations.log")
	if err := os.WriteFile(path, []byte("network-intelligence-cli decode -f x.pcapng\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &AssertionFileContains{
		TestLabel: "regex",
		FilePath:  "invocations.log",
		Regex:     `network-intelligence-cli (ask|decode|embed)`,
	}
	result := a.Execute(tmpDir, quietFeedback())
	if !result.Passed() {
		t.Errorf("Passed() = false, message = %q", result.Message())
	}
}

func TestAssertionFileContainsGlob(t *testing.T) {
	tmpDir := t.TempDir()
	sub := filepath.Join(tmpDir, "logs")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	path := filepath.Join(sub, "run-001.log")
	if err := os.WriteFile(path, []byte("network-intelligence-cli ask\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	a := &AssertionFileContains{
		TestLabel: "glob",
		FilePath:  "logs/*.log",
		Contains:  "network-intelligence-cli",
	}
	result := a.Execute(tmpDir, quietFeedback())
	if !result.Passed() {
		t.Errorf("Passed() = false, message = %q", result.Message())
	}
}

func TestAssertionFileContainsAbsent(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "invocations.log")
	if err := os.WriteFile(path, []byte("network-intelligence-cli ask\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	absentPass := &AssertionFileContains{
		TestLabel: "no-hardware",
		FilePath:  "invocations.log",
		Regex:     `network-intelligence-cli (sniffer|sdm)`,
		Absent:    true,
	}
	result := absentPass.Execute(tmpDir, quietFeedback())
	if !result.Passed() {
		t.Errorf("Absent pass: Passed() = false, message = %q", result.Message())
	}

	absentFail := &AssertionFileContains{
		TestLabel: "found-ask",
		FilePath:  "invocations.log",
		Contains:  "network-intelligence-cli ask",
		Absent:    true,
	}
	result = absentFail.Execute(tmpDir, quietFeedback())
	if result.Passed() {
		t.Error("Absent fail: Passed() = true when substring is present")
	}
}

func TestAssertionFileContainsMissingFile(t *testing.T) {
	tmpDir := t.TempDir()
	a := &AssertionFileContains{
		TestLabel: "missing",
		FilePath:  "nope.log",
		Contains:  "anything",
		Absent:    true,
	}
	result := a.Execute(tmpDir, quietFeedback())
	if result.Passed() {
		t.Error("Passed() = true for missing file even with Absent=true")
	}
}

func TestAssertionFileContainsEnvExpansion(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "env-log.txt")
	if err := os.WriteFile(path, []byte("network-intelligence-cli ask\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	t.Setenv("NI_INVOCATION_LOG", path)
	a := &AssertionFileContains{
		TestLabel: "env",
		FilePath:  "$NI_INVOCATION_LOG",
		Contains:  "network-intelligence-cli",
	}
	result := a.Execute(tmpDir, quietFeedback())
	if !result.Passed() {
		t.Errorf("Passed() = false, message = %q", result.Message())
	}
}
