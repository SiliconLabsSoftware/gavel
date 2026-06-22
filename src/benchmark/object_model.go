/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

/*
Object model — how the moving parts connect

This file holds only interfaces; concrete types live elsewhere in package benchmark.

A Suite is a loaded test plan. It yields a flat list of AiBenchmark values (Q&A rows,
project-directory tasks, and anything else the JSON loader wires up). The runner
walks that list and calls Run on each test.

AiBenchmark.Run is where work happens: it receives a GavelContext (talk to the installed
agent via Prompt, report scores and errors back into the validation context, read
suite metadata for result files) plus the filesystem root so tests can anchor paths.
On success or controlled failure paths the result carries an AiBenchmarkResult.

AiBenchmarkResult is the contract for “what happened on this invocation”: Grade for scoring
and Statistics for per-run telemetry (tokens, durations, …) consumed when building
persisted SuiteResult rows.

Net data flow:

	Suite ──► []AiBenchmark ──► AiBenchmark.Run(ctx GavelContext, root, …)
	                              │
	                              ▼
	                     (AiBenchmarkResult, error)

GavelContext is the spine shared by everything that needs the agent or the live
evaluation session; AiBenchmark/AiBenchmarkResult are the perimeter between JSON-defined tests
and that runtime.
*/

package benchmark

import (
	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// GavelContext is the interface for interacting with the gavel validation context. This is alive through one execution of
// gavel. So typically within running ONE suite.
type GavelContext interface {
	SetupAgent(f *w_go.FeedbackStyle, force bool) error
	Version() (string, error)
	// Prompt forwards to the installed agent; use ai_agent.PromptOpts, PromptOptsInDir, etc. to build options.
	Prompt(task string, opts ai_agent.PromptOptions) (ai_agent.AgentResponse, error)
	// AgentSessionReuse is true when the next main agent prompt should continue the backend session.
	// When reuse_session is enabled, this is false for the first benchmark and true for later ones.
	AgentSessionReuse() bool
	SetAgentSessionReuse(reuse bool)
	AverageScore() float64
	NumBenchmarks() int
	Errors() []string
	ReportSuccessfulResult(test AiBenchmark, grade GavelGrade)
	ReportErrorResult(test AiBenchmark, err error)
	// SuiteAgentMetadata returns name/version (and model when known) for suite result JSON.
	SuiteAgentMetadata() SuiteAgentInfo
}

// Suite of tests. Simply a collection of tests.
type Suite interface {
	RootPath() string
	SuiteId() string
	SuiteDescription() string
	// ReuseSession when true means main agent prompts after the first benchmark pass ContinueSession (per-test scoring still uses a fresh session).
	ReuseSession() bool
	Benchmarks() []AiBenchmark
	Assertions() ([]Assertion, error)
	TestCount() int
	AssertionCount() int
}

// Indivitual test result. This is what comes back from running a single test.
type AiBenchmarkResult interface {
	Grade() GavelGrade                    // The grade returned
	Statistics() ai_agent.AgentStatistics // Metrics from or about the agent (may be nil)
}

// This is an individual test. So the metadata. You Run() this test and get back AiBenchmarkResult.
type AiBenchmark interface {
	Prompt() string
	ExpectedAnswer() string
	Label() string
	ExecuteBenchmark(ctx GavelContext, rootDirectory string, f *w_go.FeedbackStyle) (AiBenchmarkResult, error)
}
