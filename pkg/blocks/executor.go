/*
Copyright © 2024-present, Meta Platforms, Inc. and affiliates
Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:
The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.
THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/

package blocks

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/facebookincubator/ttpforge/pkg/logging"
)

// These are all the different executors that could run
// our inline command
const (
	ExecutorPython            = "python3"
	ExecutorBash              = "bash"
	ExecutorSh                = "sh"
	ExecutorPowershell        = "powershell"
	ExecutorPowershellOnLinux = "pwsh"
	ExecutorRuby              = "ruby"
	ExecutorBinary            = "binary"
	ExecutorCmd               = "cmd.exe"
)

// Executor is an interface that defines the Execute method.
type Executor interface {
	Execute(ctx context.Context, execCtx TTPExecutionContext) (*ActResult, error)
}

// ScriptExecutor executes TTP steps by passing script via stdin
type ScriptExecutor struct {
	Name        string
	Inline      string
	Environment map[string]string
}

// FileExecutor executes TTP steps by calling a script file or binary with arguments
type FileExecutor struct {
	Name        string
	FilePath    string
	Args        []string
	Environment map[string]string
}

// RemoteScriptExecutor executes TTP steps on remote systems via Transport
type RemoteScriptExecutor struct {
	Name        string
	Inline      string
	Environment map[string]string
}

// RemoteFileExecutor executes script files on remote systems via Transport
type RemoteFileExecutor struct {
	Name        string
	FilePath    string
	Args        []string
	Environment map[string]string
}

// NewExecutor creates appropriate executor based on transport availability
// If execCtx.Transport is set, returns remote executors; otherwise returns local executors
func NewExecutor(executorName string, inline string, filePath string, args []string, environment map[string]string, execCtx TTPExecutionContext) Executor {
	// Use remote executors if transport is configured
	if execCtx.Transport != nil {
		if filePath != "" {
			return &RemoteFileExecutor{
				Name:        executorName,
				FilePath:    filePath,
				Args:        args,
				Environment: environment,
			}
		}
		return &RemoteScriptExecutor{
			Name:        executorName,
			Inline:      inline,
			Environment: environment,
		}
	}

	// Use local executors (original behavior)
	if filePath != "" {
		return &FileExecutor{Name: executorName, FilePath: filePath, Args: args, Environment: environment}
	}
	return &ScriptExecutor{Name: executorName, Inline: inline, Environment: environment}
}

func (e *ScriptExecutor) buildCommand(ctx context.Context) *exec.Cmd {
	if e.Name == ExecutorPowershell || e.Name == ExecutorPowershellOnLinux {
		// @lint-ignore G204
		return exec.CommandContext(ctx, e.Name, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "-")
	}
	if e.Name == ExecutorBash {
		return exec.CommandContext(ctx, ExecutorBash, "-o", "errexit")
	}

	// @lint-ignore G204
	return exec.CommandContext(ctx, e.Name)
}

// Execute runs the command
func (e *ScriptExecutor) Execute(ctx context.Context, execCtx TTPExecutionContext) (*ActResult, error) {
	// expand variables in command
	expandedInlines, err := execCtx.ExpandVariables([]string{e.Inline})
	if err != nil {
		return nil, err
	}

	body := expandedInlines[0]
	if e.Name == ExecutorPowershellOnLinux || e.Name == ExecutorPowershell {
		// Wrap the PowerShell command in a script block
		body = fmt.Sprintf("$ErrorActionPreference = 'Stop' ; &{%s}\n\n", body)
	}

	// expand variables in environment
	envAsList := append(FetchEnv(e.Environment), os.Environ()...)
	expandedEnvAsList, err := execCtx.ExpandVariables(envAsList)
	if err != nil {
		return nil, err
	}

	cmd := e.buildCommand(ctx)
	cmd.Env = expandedEnvAsList
	cmd.Dir = execCtx.Vars.WorkDir
	cmd.Stdin = strings.NewReader(body)

	return streamAndCapture(*cmd, execCtx.Cfg.Stdout, execCtx.Cfg.Stderr)
}

// Execute runs the binary with arguments
func (e *FileExecutor) Execute(ctx context.Context, execCtx TTPExecutionContext) (*ActResult, error) {
	// expand variables in command line arguments
	expandedArgs, err := execCtx.ExpandVariables(e.Args)
	if err != nil {
		return nil, err
	}

	// expand variables in environment
	envAsList := append(FetchEnv(e.Environment), os.Environ()...)
	expandedEnvAsList, err := execCtx.ExpandVariables(envAsList)
	if err != nil {
		return nil, err
	}

	var cmd *exec.Cmd
	if e.Name == ExecutorBinary {
		cmd = exec.CommandContext(ctx, e.FilePath, expandedArgs...)
	} else {
		args := append([]string{e.FilePath}, expandedArgs...)
		cmd = exec.CommandContext(ctx, e.Name, args...)
	}

	cmd.Env = expandedEnvAsList
	cmd.Dir = execCtx.Vars.WorkDir
	return streamAndCapture(*cmd, execCtx.Cfg.Stdout, execCtx.Cfg.Stderr)
}

// Execute runs an inline script on the remote system
func (e *RemoteScriptExecutor) Execute(ctx context.Context, execCtx TTPExecutionContext) (*ActResult, error) {
	if execCtx.Transport == nil {
		return nil, fmt.Errorf("remote executor requires transport")
	}

	// Expand variables in command
	expandedInlines, err := execCtx.ExpandVariables([]string{e.Inline})
	if err != nil {
		return nil, err
	}
	body := expandedInlines[0]

	// Build command string based on executor type and remote OS
	var cmd string
	remoteOS := execCtx.Transport.GetOS()

	switch e.Name {
	case ExecutorBash:
		cmd = fmt.Sprintf("bash -o errexit -c %s", shellQuote(body))
	case ExecutorSh:
		cmd = fmt.Sprintf("sh -c %s", shellQuote(body))
	case ExecutorPython:
		cmd = fmt.Sprintf("python3 -c %s", shellQuote(body))
	case ExecutorRuby:
		cmd = fmt.Sprintf("ruby -e %s", shellQuote(body))
	case ExecutorPowershell, ExecutorPowershellOnLinux:
		// Wrap PowerShell command in error handling
		wrappedBody := fmt.Sprintf("$ErrorActionPreference = 'Stop' ; &{%s}", body)
		if remoteOS == "windows" {
			cmd = fmt.Sprintf("powershell -NoLogo -NoProfile -NonInteractive -Command %s", shellQuote(wrappedBody))
		} else {
			cmd = fmt.Sprintf("pwsh -NoLogo -NoProfile -NonInteractive -Command %s", shellQuote(wrappedBody))
		}
	case ExecutorCmd:
		cmd = fmt.Sprintf("cmd.exe /c %s", shellQuote(body))
	default:
		// For unknown executors, try to execute directly
		cmd = body
	}

	// Execute on remote system
	stdout, stderr, exitCode, err := execCtx.Transport.ExecuteCommand(ctx, cmd, nil)
	if err != nil {
		return nil, err
	}

	result := &ActResult{
		Stdout: stdout,
		Stderr: stderr,
	}

	// Return error if exit code is non-zero
	if exitCode != 0 {
		return result, fmt.Errorf("command failed with exit code %d", exitCode)
	}

	return result, nil
}

// Execute runs a script file on the remote system
func (e *RemoteFileExecutor) Execute(ctx context.Context, execCtx TTPExecutionContext) (*ActResult, error) {
	if execCtx.Transport == nil {
		return nil, fmt.Errorf("remote executor requires transport")
	}

	// Expand variables in arguments
	expandedArgs, err := execCtx.ExpandVariables(e.Args)
	if err != nil {
		return nil, err
	}

	// Use transport's ExecuteScript which handles upload, execute, and cleanup
	stdout, stderr, exitCode, err := execCtx.Transport.ExecuteScript(ctx, e.FilePath, expandedArgs, nil)
	if err != nil {
		return nil, err
	}

	result := &ActResult{
		Stdout: stdout,
		Stderr: stderr,
	}

	// Return error if exit code is non-zero
	if exitCode != 0 {
		return result, fmt.Errorf("script failed with exit code %d", exitCode)
	}

	return result, nil
}

// shellQuote wraps a string in single quotes for safe shell execution
// Escapes any single quotes within the string
func shellQuote(s string) string {
	// Replace ' with '\'' (end quote, escaped quote, start quote)
	escaped := strings.ReplaceAll(s, "'", "'\\''")
	return fmt.Sprintf("'%s'", escaped)
}

// InferExecutor infers the executor based on the file extension and
// returns it as a string.
func InferExecutor(filePath string) string {
	ext := filepath.Ext(filePath)
	logging.L().Debugw("file extension inferred", "filepath", filePath, "ext", ext)
	switch ext {
	case ".sh":
		return ExecutorSh
	case ".py":
		return ExecutorPython
	case ".rb":
		return ExecutorRuby
	case ".pwsh", ".ps1":
		if runtime.GOOS == "windows" {
			return ExecutorPowershell
		}
		return ExecutorPowershellOnLinux
	case ".bat":
		return ExecutorCmd
	case "":
		return ExecutorBinary
	default:
		if runtime.GOOS == "windows" {
			return ExecutorCmd
		}
		return ExecutorSh
	}
}
