package validation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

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

func TestRawJsonSuiteBasicFields(t *testing.T) {
	suite := &RawJsonSuite{
		Root:        "/some/path",
		Id:          "test-suite-1",
		Description: "A test suite for testing",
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
}

func TestRawJsonSuiteTestCount(t *testing.T) {
	suite := &RawJsonSuite{
		QATests: []QAndATest{
			{TestLabel: "q1"},
			{TestLabel: "q2"},
		},
		DirTest: []ProjectDirectoryTest{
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
		QATests: []QAndATest{
			{TestLabel: "qa-1", TestPrompt: "Q?", ExpectedOutput: "A"},
		},
		DirTest: []ProjectDirectoryTest{
			{TestLabel: "dir-1", Directory: "/tmp", TestPrompt: "fix it"},
		},
	}
	tests := suite.Tests()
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
	tests := suite.Tests()
	if len(tests) != 0 {
		t.Errorf("Tests() returned %d, want 0", len(tests))
	}
}

func TestRawJsonSuiteTestOrder(t *testing.T) {
	suite := &RawJsonSuite{
		QATests: []QAndATest{
			{TestLabel: "qa-1"},
			{TestLabel: "qa-2"},
		},
		DirTest: []ProjectDirectoryTest{
			{TestLabel: "dir-1"},
		},
	}
	tests := suite.Tests()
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
	sr := NewSuiteResult("suite-42", now)
	if sr.SuiteId != "suite-42" {
		t.Errorf("SuiteId = %q, want %q", sr.SuiteId, "suite-42")
	}
	if sr.ExecutionTime != now.Format(time.RFC3339) {
		t.Errorf("ExecutionTime = %q, want %q", sr.ExecutionTime, now.Format(time.RFC3339))
	}
	if len(sr.Tests) != 0 {
		t.Errorf("Tests should be empty initially, got %d", len(sr.Tests))
	}
}

func TestRecordTestResult(t *testing.T) {
	sr := NewSuiteResult("s", time.Now())
	grade := GavelGrade{Score: 8, Description: "Excellent"}
	sr.RecordTestResult("test-1", grade, 2*time.Second)

	if len(sr.Tests) != 1 {
		t.Fatalf("expected 1 test, got %d", len(sr.Tests))
	}
	rec := sr.Tests[0]
	if rec.Label != "test-1" {
		t.Errorf("Label = %q", rec.Label)
	}
	if rec.Grade != 8 {
		t.Errorf("Grade = %d, want 8", rec.Grade)
	}
	if rec.GradeDescription != "Excellent" {
		t.Errorf("GradeDescription = %q", rec.GradeDescription)
	}
	if rec.DurationSeconds < 1.9 || rec.DurationSeconds > 2.1 {
		t.Errorf("DurationSeconds = %f, want ~2.0", rec.DurationSeconds)
	}
	if rec.Error != "" {
		t.Errorf("Error should be empty, got %q", rec.Error)
	}
}

func TestRecordTestError(t *testing.T) {
	sr := NewSuiteResult("s", time.Now())
	sr.RecordTestError("test-err", os.ErrNotExist, 500*time.Millisecond)

	if len(sr.Tests) != 1 {
		t.Fatalf("expected 1 test, got %d", len(sr.Tests))
	}
	rec := sr.Tests[0]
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

func TestFinalize(t *testing.T) {
	sr := NewSuiteResult("s", time.Now())
	sr.RecordTestResult("t1", GavelGrade{Score: 8, Description: "ok"}, time.Second)
	sr.RecordTestResult("t2", GavelGrade{Score: 6, Description: "ok"}, time.Second)
	sr.RecordTestError("t3", os.ErrPermission, time.Second)

	sr.Finalize(3*time.Second, 7.0)

	if sr.Summary.TotalTests != 3 {
		t.Errorf("TotalTests = %d, want 3", sr.Summary.TotalTests)
	}
	if sr.Summary.Errors != 1 {
		t.Errorf("Errors = %d, want 1", sr.Summary.Errors)
	}
	if sr.Summary.AverageScore != 7.0 {
		t.Errorf("AverageScore = %f, want 7.0", sr.Summary.AverageScore)
	}
	if sr.Summary.TotalDurationSeconds < 2.9 {
		t.Errorf("TotalDurationSeconds = %f, want ~3.0", sr.Summary.TotalDurationSeconds)
	}
}

func TestFinalizeNoErrors(t *testing.T) {
	sr := NewSuiteResult("s", time.Now())
	sr.RecordTestResult("t1", GavelGrade{Score: 10, Description: "perfect"}, time.Second)
	sr.Finalize(time.Second, 10.0)

	if sr.Summary.Errors != 0 {
		t.Errorf("Errors = %d, want 0", sr.Summary.Errors)
	}
}

func TestWriteToFile(t *testing.T) {
	tmpDir := t.TempDir()
	startTime := time.Date(2026, 3, 13, 14, 30, 0, 0, time.UTC)
	sr := NewSuiteResult("write-test", startTime)
	sr.RecordTestResult("t1", GavelGrade{Score: 9, Description: "great"}, time.Second)
	sr.Finalize(time.Second, 9.0)

	path, err := sr.WriteToFile(tmpDir)
	if err != nil {
		t.Fatalf("WriteToFile() error: %v", err)
	}

	if filepath.Dir(path) != filepath.Join(tmpDir, "result") {
		t.Errorf("result not written to result/ subdir: %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}

	var loaded SuiteResult
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("Unmarshal() error: %v", err)
	}
	if loaded.SuiteId != "write-test" {
		t.Errorf("loaded SuiteId = %q", loaded.SuiteId)
	}
	if len(loaded.Tests) != 1 {
		t.Errorf("loaded Tests = %d, want 1", len(loaded.Tests))
	}
	if loaded.Summary.AverageScore != 9.0 {
		t.Errorf("loaded AverageScore = %f", loaded.Summary.AverageScore)
	}
}

func TestWriteToFileCreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	nested := filepath.Join(tmpDir, "nested", "deep")
	sr := NewSuiteResult("dir-create", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	sr.Finalize(0, 0)

	_, err := sr.WriteToFile(nested)
	if err != nil {
		t.Fatalf("WriteToFile() error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(nested, "result")); os.IsNotExist(err) {
		t.Error("result directory was not created")
	}
}

func TestQAndATestAccessors(t *testing.T) {
	test := &QAndATest{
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

func TestQAndATestResultGrade(t *testing.T) {
	grade := GavelGrade{Score: 7, Description: "Very good"}
	result := &QAndATestResult{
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
	for score := 1; score <= 10; score++ {
		grade, _ := GetGrade(score)
		if !containsSubstring(prompt, grade.Description) {
			t.Errorf("prompt missing description for score %d: %q", score, grade.Description)
		}
	}
}

func TestQAndATestRunWithDummy(t *testing.T) {
	ctx, err := CreateGavelContext("dummy")
	if err != nil {
		t.Fatalf("CreateGavelContext error: %v", err)
	}
	test := &QAndATest{
		TestLabel:      "dummy-run",
		TestPrompt:     "What is 2+2?",
		ExpectedOutput: "4",
	}
	f := quietFeedback()
	result, err := test.Run(ctx, "/tmp", f)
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

func TestProjectDirectoryTestAccessors(t *testing.T) {
	test := &ProjectDirectoryTest{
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

func TestProjectDirectoryTestResultGrade(t *testing.T) {
	result := &ProjectDirectoryTestResult{
		ObtainedGrade: GavelGrade{Score: 10, Description: "Perfect"},
	}
	if result.Grade().Score != 10 {
		t.Errorf("Grade().Score = %d, want 10", result.Grade().Score)
	}
}

func TestProjectDirectoryTestRunWithDummy(t *testing.T) {
	ctx, err := CreateGavelContext("dummy")
	if err != nil {
		t.Fatalf("CreateGavelContext error: %v", err)
	}
	test := &ProjectDirectoryTest{
		TestLabel:  "dummy-dir-test",
		Directory:  "/tmp",
		TestPrompt: "Do something useful",
	}
	f := quietFeedback()
	result, err := test.Run(ctx, test.Directory, f)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result == nil {
		t.Fatal("Run() returned nil result")
	}
	if result.Grade().Score != 10 {
		t.Errorf("Grade().Score = %d, want 10 (dummy always succeeds)", result.Grade().Score)
	}
}
