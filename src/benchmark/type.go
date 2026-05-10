/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
)

// GavelContextImplementation is the concrete implementation of GavelContext
type GavelContextImplementation struct {
	agent             ai_agent.InstalledAgent
	errors            []string
	sumScores         int
	numBenchmarks     int
	agentSessionReuse bool
}

// Raw JSON of a suite
type RawJsonSuite struct {
	Root              string
	Id                string                 `json:"id"`
	Description       string                 `json:"description"`
	ReuseSessionValue bool                   `json:"reuse_session"`
	QATests           []QAndATest            `json:"q-and-a"`
	DirTest           []ProjectDirectoryTest `json:"project-directory"`
}

func (rjs *RawJsonSuite) RootPath() string {
	return rjs.Root
}

func (rjs *RawJsonSuite) SuiteId() string {
	return rjs.Id
}

func (rjs *RawJsonSuite) SuiteDescription() string {
	return rjs.Description
}

func (rjs *RawJsonSuite) ReuseSession() bool {
	return rjs.ReuseSessionValue
}

func (rjs *RawJsonSuite) TestCount() int {
	return len(rjs.QATests) + len(rjs.DirTest)
}

func (rjs *RawJsonSuite) Benchmarks() []AiBenchmark {
	var tests []AiBenchmark
	for i := range rjs.QATests {
		tests = append(tests, &rjs.QATests[i])
	}
	for i := range rjs.DirTest {
		tests = append(tests, &rjs.DirTest[i])
	}
	return tests
}
