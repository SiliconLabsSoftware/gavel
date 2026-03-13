package validation

import "testing"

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
