/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

func (ctx *GavelContextImplementation) SetupAgent(f *w_go.FeedbackStyle, force bool) error {
	appendGithubPath := func() error {
		return ai_agent.AppendBinaryLocationToGithubPath(ctx.agent.PathAddition())
	}

	// If we're not forcing, and agent exists, we just print it out and move on.
	if !force {
		version, err := ctx.agent.Version()
		if err == nil {
			f.Printf("%v Agent '%s' already exists, and the version version is: %s\n", f.Emoji(w_go.EmojiMagnifierRight), ctx.agent.Name(), version)
			return appendGithubPath()
		}
	}

	err := ctx.agent.Setup(f)
	if err != nil {
		return err
	}
	if err := appendGithubPath(); err != nil {
		return err
	}
	version, err := ctx.agent.Version()
	if err == nil {
		f.Printf("%v Agent '%s' was setup, and the version version is: %s\n", f.Emoji(w_go.EmojiMagnifierRight), ctx.agent.Name(), version)
		return nil
	} else {
		return fmt.Errorf("Setup executed, but version could not be determined: %v", err)
	}
}

func (ctx *GavelContextImplementation) ReportSuccessfulResult(test AiBenchmark, grade GavelGrade) {
	ctx.sumScores += grade.Score
	ctx.numBenchmarks++
}

func (ctx *GavelContextImplementation) ReportErrorResult(test AiBenchmark, err error) {
	ctx.numBenchmarks++
	ctx.errors = append(ctx.errors, formatBenchmarkError(test.Label(), err))
}

func (ctx *GavelContextImplementation) Version() (string, error) {
	ver, err := ctx.agent.Version()
	if err != nil {
		return ver, err
	}
	return ctx.agent.Name() + " version: " + ver, nil
}

func (ctx *GavelContextImplementation) Prompt(task string, opts ai_agent.PromptOptions) (ai_agent.AgentResponse, error) {
	opts = ctx.applyPromptOptions(opts)
	if ctx.agentTimeout > 0 && opts.Timeout == 0 {
		opts.Timeout = ctx.agentTimeout
	}
	if opts.Style != nil {
		if shouldStreamAgentOutput(opts.Style) {
			opts.Style.Printf("%v Sending a prompt to agent '%s' in directory '%s'\n", opts.Style.Emoji(w_go.EmojiPointRight), ctx.agent.Name(), opts.Directory)
		} else {
			opts.Style.Printf("%v Sending a prompt to agent '%s' in directory '%s':\n%s\n", opts.Style.Emoji(w_go.EmojiPointRight), ctx.agent.Name(), opts.Directory, opts.Style.FormatAiContent(task, false))
		}
	}

	answer, err := ctx.agent.Prompt(task, opts)
	if err != nil {
		return answer, enrichAgentError(err, answer)
	}
	if opts.Style != nil && !shouldStreamAgentOutput(opts.Style) {
		opts.Style.Printf("%v Received an answer from agent '%s':\n%s\n", opts.Style.Emoji(w_go.EmojiPointLeft), ctx.agent.Name(), opts.Style.FormatAiContent(answer.Response(), true))
	}
	return answer, nil
}

func (ctx *GavelContextImplementation) AverageScore() float64 {
	if ctx.numBenchmarks == 0 {
		return 0.0
	}
	return float64(ctx.sumScores) / float64(ctx.numBenchmarks)
}

func (ctx *GavelContextImplementation) Agent() ai_agent.InstalledAgent {
	return ctx.agent
}

func (ctx *GavelContextImplementation) SuiteAgentMetadata() SuiteAgentInfo {
	info := SuiteAgentInfo{Agent: ctx.agent.Name()}
	if v, err := ctx.agent.Version(); err == nil {
		info.Version = v
	}
	switch ctx.agent.Name() {
	case ai_agent.CURSOR:
		if m := os.Getenv("CURSOR_MODEL"); m != "" {
			info.Model = m
		}
	case ai_agent.COPILOT:
		if m := os.Getenv("COPILOT_MODEL"); m != "" {
			info.Model = m
		}
	}
	return info
}

func (ctx *GavelContextImplementation) AgentSessionReuse() bool {
	return ctx.agentSessionReuse && ctx.benchmarksExecuted > 0
}

func (ctx *GavelContextImplementation) SetAgentSessionReuse(reuse bool) {
	ctx.agentSessionReuse = reuse
	if !reuse {
		ctx.benchmarksExecuted = 0
	}
}

func (ctx *GavelContextImplementation) markBenchmarkExecuted() {
	ctx.benchmarksExecuted++
}

func (ctx *GavelContextImplementation) NumBenchmarks() int {
	return ctx.numBenchmarks
}

func (ctx *GavelContextImplementation) Errors() []string {
	return ctx.errors
}

func CreateGavelContext(agentName string, agentTimeout time.Duration) (GavelContext, error) {
	agent, err := ai_agent.ActivateAgent(agentName)
	if err != nil {
		return nil, err
	}
	return &GavelContextImplementation{
		agent:        agent,
		agentTimeout: agentTimeout,
	}, nil
}

func (ctx *GavelContextImplementation) applyPromptOptions(opts ai_agent.PromptOptions) ai_agent.PromptOptions {
	if ctx.suiteAgentSharePath != "" && opts.SharePath == "" {
		ctx.suiteAgentShareSeq++
		opts.SharePath = fmt.Sprintf("%s-prompt-%03d", ctx.suiteAgentSharePath, ctx.suiteAgentShareSeq)
	}
	return opts
}

func (ctx *GavelContextImplementation) setSuiteAgentSharePath(path string) {
	ctx.suiteAgentSharePath = path
	ctx.suiteAgentShareSeq = 0
}

// JSON loader for the suite
func LoadSuite(filename string) (Suite, error) {
	buf, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var suite RawJsonSuite
	suite.Root = filepath.Dir(filename)
	err = json.Unmarshal(buf, &suite)
	if err != nil {
		return nil, err
	}

	return &suite, nil
}

// promptOptsForAgentStep builds PromptOptions for a suite test step against directory, honoring suite-level session reuse on ctx.
func promptOptsForAgentStep(directory string, ctx GavelContext, style *w_go.FeedbackStyle) ai_agent.PromptOptions {
	return ai_agent.NewPromptOptions(directory, ctx.AgentSessionReuse(), "", style)
}

func prepareAgentSuiteSharePath(filename string, suite Suite) (string, error) {
	suiteName := strings.TrimSpace(suite.SuiteId())
	if suiteName == "" {
		suiteName = strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	}
	suiteName = sanitizeAgentSharePathComponent(suiteName)
	sharePath := filepath.FromSlash("./" + path.Join("agent-logs", runtime.GOOS, suiteName))
	absSharePath, err := filepath.Abs(sharePath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve agent share directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absSharePath), 0755); err != nil {
		return "", fmt.Errorf("failed to create agent share directory: %w", err)
	}
	return absSharePath, nil
}

func sanitizeAgentSharePathComponent(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.TrimSpace(strings.ToLower(name)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-_")
	if out == "" {
		return "suite"
	}
	return out
}

func ExecuteSuiteFromFilename(context GavelContext, filename string, stopOnError bool, f *w_go.FeedbackStyle) error {
	f.Printf("%v Loading suite from %s\n", f.Emoji(w_go.EmojiBook), filename)
	suite, err := LoadSuite(filename)
	if err != nil {
		return err
	}
	assertions, err := suite.Assertions()
	if err != nil {
		return err
	}
	if suite.SuiteId() != "" {
		f.Printf("%v Suite ID: %s\n", f.Emoji(w_go.EmojiBook), suite.SuiteId())
	}
	if suite.SuiteDescription() != "" {
		f.Printf("%v Description: %s\n", f.Emoji(w_go.EmojiBook), suite.SuiteDescription())
	}
	if impl, ok := context.(*GavelContextImplementation); ok {
		defer impl.SetAgentSessionReuse(false)
		defer impl.setSuiteAgentSharePath("")
	}

	suiteStart := time.Now()
	if impl, ok := context.(*GavelContextImplementation); ok {
		sharePath, err := prepareAgentSuiteSharePath(filename, suite)
		if err != nil {
			return err
		}
		impl.setSuiteAgentSharePath(sharePath)
		f.Printf("%v Agent share log base: %s\n", f.Emoji(w_go.EmojiBook), sharePath)
	}
	suiteResult := NewSuiteResult(suite.SuiteId(), suiteStart, context.SuiteAgentMetadata())
	for i, bm := range suite.Benchmarks() {
		// Continue only from the second test onward. The first test must start a fresh
		// backend session so agents like Copilot (--continue) do not inherit a stale
		// working directory from an unrelated prior run.
		if impl, ok := context.(*GavelContextImplementation); ok {
			impl.SetAgentSessionReuse(suite.ReuseSession() && i > 0)
		}
		fmt.Printf("%v Running test %d of %d\n", f.Emoji(w_go.EmojiMagnifierRight), i+1, suite.TestCount())
		// Run method returns either result, or err. Both are not non-nil.
		result, err := bm.ExecuteBenchmark(context, suite.RootPath(), f)

		// Now report results to individual suite, and the overal context stats.
		if err != nil {
			f.PrintfAnyway("%v Benchmark %q failed: %s\n", f.Emoji(w_go.EmojiFail), bm.Label(), formatError(err))
			context.ReportErrorResult(bm, err)                // This goes just for overall stats printout
			suiteResult.RecordBenchmarkError(bm.Label(), err) // This is actually recorded in the suite result JSON.
			if stopOnError {
				f.Printf("%v Stopping suite after error (--stop-on-error).\n", f.Emoji(w_go.EmojiFail))
				return fmt.Errorf("Error encountered and --stop-on-error was specified: %v", err)
			}
		} else {
			context.ReportSuccessfulResult(bm, result.Grade())    // This goes just for overall stats printout
			suiteResult.RecordBenchmarkResult(bm.Label(), result) // This is actually recorded in the suite result JSON.
		}
		if impl, ok := context.(*GavelContextImplementation); ok {
			impl.markBenchmarkExecuted()
		}
	}

	for i, assertion := range assertions {
		fmt.Printf("%v Running assertion %d of %d\n", f.Emoji(w_go.EmojiMagnifierRight), i+1, suite.AssertionCount())
		result := assertion.Execute(suite.RootPath(), f)
		if err := result.ExecutionError(); err != nil {
			f.PrintfAnyway("%v Assertion %q failed to execute: %s\n", f.Emoji(w_go.EmojiFail), assertion.Label(), formatError(err))
		} else if result.Passed() {
			f.PrintfAnyway("%v Assertion %q passed: %s\n", f.Emoji(w_go.EmojiCheck), assertion.Label(), result.Message())
		} else {
			f.PrintfAnyway("%v Assertion %q failed: %s\n", f.Emoji(w_go.EmojiFail), assertion.Label(), result.Message())
		}
		suiteResult.RecordAssertionResult(assertion, result)
		if !result.Passed() && stopOnError {
			f.Printf("%v Stopping suite after failed assertion (--stop-on-error).\n", f.Emoji(w_go.EmojiFail))
			return fmt.Errorf("Assertion %q failed and --stop-on-error was specified", assertion.Label())
		}
	}

	totalDuration := time.Since(suiteStart)
	suiteResult.Finalize(totalDuration, context.AverageScore())

	f.PrintfAnyway("%v Suite completed. Average Score: %.2f over %d tests.\n", f.Emoji(w_go.EmojiTrophy), context.AverageScore(), context.NumBenchmarks())
	if suiteResult.Summary.AssertionSummary.Total > 0 {
		summary := suiteResult.Summary.AssertionSummary
		f.PrintfAnyway("%v Assertions: %d passed, %d failed, %d total.\n", f.Emoji(w_go.EmojiCheck), summary.Passed, summary.Failed, summary.Total)
		for _, rec := range suiteResult.Assertions {
			if rec.Passed {
				f.PrintfAnyway("  %v %s (%s): pass — %s\n", f.Emoji(w_go.EmojiCheck), rec.Label, rec.Type, rec.Message)
			} else {
				f.PrintfAnyway("  %v %s (%s): fail — %s\n", f.Emoji(w_go.EmojiFail), rec.Label, rec.Type, rec.Message)
			}
		}
	}
	if len(context.Errors()) > 0 {
		f.PrintfAnyway("%v %d Errors occurred during the suite execution:\n", f.Emoji(w_go.EmojiFail), len(context.Errors()))
		for _, err := range context.Errors() {
			f.PrintfAnyway("  %v %s\n", f.Emoji(w_go.EmojiSubtree), err)
		}
	}

	resultPath, err := suiteResult.WriteToFile(".")
	if err != nil {
		f.PrintfAnyway("%v Failed to write results file: %v\n", f.Emoji(w_go.EmojiFail), err)
	} else {
		f.PrintfAnyway("%v Results written to %s\n", f.Emoji(w_go.EmojiBook), resultPath)
	}

	return nil
}
