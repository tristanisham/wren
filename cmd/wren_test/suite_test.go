package main

// A port of util/test.py: runs every script in test/ (and the examples) with
// this test runner and checks the expectations written in their comments.
//
// The test binary re-executes itself as the runner, so `go test ./...` needs
// neither Python nor a separately built binary.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const runnerEnv = "WREN_TEST_RUN_AS_RUNNER"

func TestMain(m *testing.M) {
	if os.Getenv(runnerEnv) == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

var (
	expectPattern             = regexp.MustCompile(`// expect: ?(.*)`)
	expectErrorPattern        = regexp.MustCompile(`// expect error`)
	expectErrorLinePattern    = regexp.MustCompile(`// expect error line (\d+)`)
	expectRuntimeErrorPattern = regexp.MustCompile(`// expect (handled )?runtime error: (.+)`)
	errorPattern              = regexp.MustCompile(`\[.* line (\d+)\] Error`)
	stackTracePattern         = regexp.MustCompile(`(?:\[\./)?test/.* line (\d+)\] in`)
	stdinPattern              = regexp.MustCompile(`// stdin: (.*)`)
	skipPattern               = regexp.MustCompile(`// skip: (.*)`)
	nontestPattern            = regexp.MustCompile(`// nontest`)
)

type expectedOutput struct {
	text string
	line int
}

type suiteTest struct {
	path               string
	output             []expectedOutput
	compileErrors      map[int]bool
	runtimeErrorLine   int
	runtimeErrorMsg    string
	hasRuntimeErrorMsg bool
	exitCode           int
	input              []byte
	failures           []string
}

func (t *suiteTest) fail(format string, args ...any) {
	if len(args) > 0 {
		format = fmt.Sprintf(format, args...)
	}
	t.failures = append(t.failures, format)
}

// parse reads the expectations from the test file. It returns false for
// skipped and non-test files.
func (t *suiteTest) parse(root string) (ok bool, expectations int) {
	data, err := os.ReadFile(filepath.Join(root, t.path))
	if err != nil {
		t.fail("%v", err)
		return true, 0
	}
	// Python decodes the file as UTF-8 with replacement characters.
	text := strings.ToValidUTF8(string(data), "\uFFFD")

	t.compileErrors = map[int]bool{}
	var inputLines []string
	lineNum := 1
	for _, line := range regexp.MustCompile("\n|\r\n").Split(text, -1) {
		if len(line) == 0 {
			lineNum++
			continue
		}

		if m := expectPattern.FindStringSubmatch(line); m != nil {
			t.output = append(t.output, expectedOutput{m[1], lineNum})
			expectations++
		}

		// Go's regexp has no lookahead; emulate `// expect error(?! line)`.
		if loc := expectErrorPattern.FindStringIndex(line); loc != nil &&
			!strings.HasPrefix(line[loc[1]:], " line") {
			t.compileErrors[lineNum] = true
			t.exitCode = 65
			expectations++
		}

		if m := expectErrorLinePattern.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			t.compileErrors[n] = true
			t.exitCode = 65
			expectations++
		}

		if m := expectRuntimeErrorPattern.FindStringSubmatch(line); m != nil {
			t.runtimeErrorLine = lineNum
			t.runtimeErrorMsg = m[2]
			t.hasRuntimeErrorMsg = true
			if m[1] != "handled " {
				t.exitCode = 70
			}
			expectations++
		}

		if m := stdinPattern.FindStringSubmatch(line); m != nil {
			inputLines = append(inputLines, m[1])
		}

		if skipPattern.MatchString(line) || nontestPattern.MatchString(line) {
			return false, 0
		}

		lineNum++
	}

	if len(inputLines) > 0 {
		t.input = []byte(strings.Join(inputLines, "\n"))
	}
	return true, expectations
}

func (t *suiteTest) run(root string, isExample bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], t.path)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), runnerEnv+"=1")
	cmd.Stdin = bytes.NewReader(t.input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() != nil {
		t.fail("Timed out.")
		return
	}
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.fail("Could not run test: %v", err)
			return
		}
		exitCode = exitErr.ExitCode()
	}

	t.validate(isExample, exitCode, stdout.String(), stderr.String())
}

func (t *suiteTest) validate(isExample bool, exitCode int, out, errOut string) {
	if len(t.compileErrors) > 0 && t.hasRuntimeErrorMsg {
		t.fail("Test error: Cannot expect both compile and runtime errors.")
		return
	}

	out = strings.ReplaceAll(out, "\r\n", "\n")
	errOut = strings.ReplaceAll(errOut, "\r\n", "\n")

	errorLines := strings.Split(errOut, "\n")

	if t.hasRuntimeErrorMsg {
		t.validateRuntimeError(errorLines)
	} else {
		t.validateCompileErrors(errorLines)
	}

	if exitCode != t.exitCode {
		t.fail("Expected return code %d and got %d. Stderr:", t.exitCode, exitCode)
		t.failures = append(t.failures, errorLines...)
	}

	// Ignore output from examples.
	if isExample {
		return
	}

	t.validateOutput(out)
}

func (t *suiteTest) validateRuntimeError(errorLines []string) {
	if len(errorLines) < 2 {
		t.fail("Expected runtime error %q and got none.", t.runtimeErrorMsg)
		return
	}

	// Skip any compile errors. This can happen if there is a compile error
	// in a module loaded by the module being tested.
	line := 0
	for line < len(errorLines) && errorPattern.MatchString(errorLines[line]) {
		line++
	}

	if line >= len(errorLines) || errorLines[line] != t.runtimeErrorMsg {
		t.fail("Expected runtime error %q and got:", t.runtimeErrorMsg)
		if line < len(errorLines) {
			t.fail("%s", errorLines[line])
		}
		return
	}

	// Make sure the stack trace has the right line. Skip over any lines
	// that come from builtin libraries.
	stackLines := errorLines[line+1:]
	for _, stackLine := range stackLines {
		if m := stackTracePattern.FindStringSubmatch(stackLine); m != nil {
			n, _ := strconv.Atoi(m[1])
			if n != t.runtimeErrorLine {
				t.fail("Expected runtime error on line %d but was on line %d.",
					t.runtimeErrorLine, n)
			}
			return
		}
	}

	t.fail("Expected stack trace and got:")
	t.failures = append(t.failures, stackLines...)
}

func (t *suiteTest) validateCompileErrors(errorLines []string) {
	// Validate that every compile error was expected.
	found := map[int]bool{}
	for _, line := range errorLines {
		if m := errorPattern.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			if t.compileErrors[n] {
				found[n] = true
			} else {
				t.fail("Unexpected error:")
				t.fail("%s", line)
			}
		} else if line != "" {
			t.fail("Unexpected output on stderr:")
			t.fail("%s", line)
		}
	}

	// Validate that every expected error occurred.
	for line := range t.compileErrors {
		if !found[line] {
			t.fail("Missing expected error on line %d.", line)
		}
	}
}

func (t *suiteTest) validateOutput(out string) {
	// Remove the trailing last empty line.
	outLines := strings.Split(out, "\n")
	if outLines[len(outLines)-1] == "" {
		outLines = outLines[:len(outLines)-1]
	}

	index := 0
	for _, line := range outLines {
		// Python decodes output as UTF-8 and would fail on invalid bytes;
		// compare the raw text here.
		if index >= len(t.output) {
			t.fail("Got output %q when none was expected.", line)
		} else if t.output[index].text != line {
			t.fail("Expected output %q on line %d and got %q.",
				t.output[index].text, t.output[index].line, line)
		}
		index++
	}

	for ; index < len(t.output); index++ {
		t.fail("Missing expected output %q on line %d.",
			t.output[index].text, t.output[index].line)
	}
}

// collect lists the .wren files under dir (relative to root), skipping the
// top-level directories in ignored.
func collect(t *testing.T, root, dir string, ignored ...string) []string {
	var paths []string
	base := filepath.Join(root, dir)
	err := filepath.WalkDir(base, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if filepath.Dir(path) == base {
				for _, ig := range ignored {
					if d.Name() == ig {
						return filepath.SkipDir
					}
				}
			}
			return nil
		}
		if filepath.Ext(path) != ".wren" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

func TestSuite(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	type group struct {
		name      string
		paths     []string
		isExample bool
	}
	var examples []string
	for _, p := range collect(t, root, "example") {
		// Don't run examples that require user input, or the slow one.
		if strings.Contains(p, "animals") || strings.Contains(p, "guess_number") ||
			strings.Contains(p, "skynet") {
			continue
		}
		examples = append(examples, p)
	}
	groups := []group{
		{"test", collect(t, root, "test", "api", "benchmark"), false},
		{"api", collect(t, root, "test/api"), false},
		{"example", examples, true},
	}

	total, expectations := 0, 0
	for _, g := range groups {
		for _, path := range g.paths {
			st := &suiteTest{path: path}
			ok, n := st.parse(root)
			if !ok {
				continue
			}
			total++
			expectations += n
			t.Run(path, func(t *testing.T) {
				t.Parallel()
				st.run(root, g.isExample)
				for _, f := range st.failures {
					t.Error(f)
				}
			})
		}
	}
	t.Logf("%d tests (%d expectations)", total, expectations)
}
