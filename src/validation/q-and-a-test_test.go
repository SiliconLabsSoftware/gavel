package validation

import (
	"testing"
)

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
