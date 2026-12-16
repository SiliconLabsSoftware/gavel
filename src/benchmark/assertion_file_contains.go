// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package benchmark

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// AssertionFileContains checks that a file (or glob match) contains, or does not
// contain, a substring or regular expression. File paths may include environment
// variables (expanded via os.ExpandEnv) and filepath globs. Absolute paths are
// used as-is after expansion; relative paths are joined with the suite root.
type AssertionFileContains struct {
	TestLabel string
	FilePath  string
	Contains  string
	Regex     string
	Absent    bool
}

func (a *AssertionFileContains) Label() string {
	return a.TestLabel
}

func (a *AssertionFileContains) Type() string {
	return "file-contains"
}

func (a *AssertionFileContains) Execute(rootDirectory string, f *w_go.FeedbackStyle) AssertionResult {
	expanded := os.ExpandEnv(a.FilePath)
	pattern := expanded
	if !filepath.IsAbs(pattern) {
		pattern = filepath.Join(rootDirectory, pattern)
	}

	matches, err := filepath.Glob(pattern)
	if err != nil {
		return &assertionEvalResult{
			passed:  false,
			message: fmt.Sprintf("invalid glob pattern %q", a.FilePath),
			err:     err,
		}
	}
	// filepath.Glob does not error on a literal path with no metacharacters that
	// simply does not exist; it returns a nil/empty slice. Treat zero matches as
	// failure even for Absent — a missing harness log must not silently pass.
	if len(matches) == 0 {
		// Also try a direct Stat for non-glob absolute/relative paths so the
		// message distinguishes "no glob matches" from "file missing".
		if _, statErr := os.Stat(pattern); statErr != nil && !hasGlobMeta(pattern) {
			return &assertionEvalResult{
				passed:  false,
				message: fmt.Sprintf("file does not exist: %s", a.FilePath),
			}
		}
		return &assertionEvalResult{
			passed:  false,
			message: fmt.Sprintf("no files matched pattern: %s", a.FilePath),
		}
	}

	var re *regexp.Regexp
	if a.Regex != "" {
		re, err = regexp.Compile(a.Regex)
		if err != nil {
			return &assertionEvalResult{
				passed:  false,
				message: fmt.Sprintf("invalid regex %q", a.Regex),
				err:     err,
			}
		}
	}

	anySatisfied := false
	var lastDetail string
	for _, path := range matches {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if info.IsDir() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return &assertionEvalResult{
				passed:  false,
				message: fmt.Sprintf("failed to read %s", path),
				err:     err,
			}
		}
		content := string(data)
		hit := false
		if re != nil {
			hit = re.MatchString(content)
			lastDetail = fmt.Sprintf("regex %q in %s", a.Regex, path)
		} else {
			hit = strings.Contains(content, a.Contains)
			lastDetail = fmt.Sprintf("substring %q in %s", a.Contains, path)
		}
		satisfied := hit
		if a.Absent {
			satisfied = !hit
		}
		if satisfied {
			anySatisfied = true
			break
		}
	}

	if anySatisfied {
		prefix := "found"
		if a.Absent {
			prefix = "did not find"
		}
		return &assertionEvalResult{
			passed:  true,
			message: fmt.Sprintf("%s %s", prefix, lastDetail),
		}
	}

	if a.Absent {
		return &assertionEvalResult{
			passed:  false,
			message: fmt.Sprintf("expected absence but found %s", lastDetail),
		}
	}
	return &assertionEvalResult{
		passed:  false,
		message: fmt.Sprintf("expected %s", lastDetail),
	}
}

func hasGlobMeta(path string) bool {
	return strings.ContainsAny(path, "*?[")
}
