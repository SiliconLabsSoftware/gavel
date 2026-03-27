package validation

import (
	"testing"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

func quietFeedback() *w_go.FeedbackStyle {
	return &w_go.FeedbackStyle{NoEmoji: true, Quiet: true}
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
