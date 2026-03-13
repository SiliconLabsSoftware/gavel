package validation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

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
