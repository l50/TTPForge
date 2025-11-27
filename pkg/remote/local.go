/*
Copyright © 2023-present, Meta Platforms, Inc. and affiliates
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

package remote

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
)

// LocalTransport represents local execution (no remote connection).
// It implements the Transport interface for consistency but all operations
// are performed on the local system.
type LocalTransport struct {
	workDir string
}

// NewLocalTransport creates a new local transport
func NewLocalTransport() Transport {
	wd, _ := os.Getwd()
	return &LocalTransport{
		workDir: wd,
	}
}

// Connect is a no-op for local transport
func (t *LocalTransport) Connect(ctx context.Context) error {
	return nil
}

// ExecuteCommand runs a command locally
func (t *LocalTransport) ExecuteCommand(ctx context.Context, cmd string, stdin io.Reader) (stdout, stderr string, exitCode int, err error) {
	// Determine shell based on OS
	var shell string
	var shellArg string
	if runtime.GOOS == "windows" {
		shell = "cmd.exe"
		shellArg = "/c"
	} else {
		shell = "sh"
		shellArg = "-c"
	}

	execCmd := exec.CommandContext(ctx, shell, shellArg, cmd)
	execCmd.Dir = t.workDir

	var stdoutBuf, stderrBuf bytes.Buffer
	execCmd.Stdout = &stdoutBuf
	execCmd.Stderr = &stderrBuf
	if stdin != nil {
		execCmd.Stdin = stdin
	}

	err = execCmd.Run()
	stdout = stdoutBuf.String()
	stderr = stderrBuf.String()

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return stdout, stderr, exitErr.ExitCode(), nil
		}
		return stdout, stderr, -1, err
	}

	return stdout, stderr, 0, nil
}

// ExecuteScript runs a script file locally
func (t *LocalTransport) ExecuteScript(ctx context.Context, scriptPath string, args []string, stdin io.Reader) (stdout, stderr string, exitCode int, err error) {
	cmdArgs := append([]string{scriptPath}, args...)
	execCmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
	execCmd.Dir = t.workDir

	var stdoutBuf, stderrBuf bytes.Buffer
	execCmd.Stdout = &stdoutBuf
	execCmd.Stderr = &stderrBuf
	if stdin != nil {
		execCmd.Stdin = stdin
	}

	err = execCmd.Run()
	stdout = stdoutBuf.String()
	stderr = stderrBuf.String()

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return stdout, stderr, exitErr.ExitCode(), nil
		}
		return stdout, stderr, -1, err
	}

	return stdout, stderr, 0, nil
}

// UploadFile is essentially a file copy for local transport
func (t *LocalTransport) UploadFile(ctx context.Context, localPath, remotePath string) error {
	input, err := os.ReadFile(localPath)
	if err != nil {
		return fmt.Errorf("failed to read source file: %w", err)
	}

	err = os.WriteFile(remotePath, input, 0644)
	if err != nil {
		return fmt.Errorf("failed to write destination file: %w", err)
	}

	return nil
}

// DownloadFile is essentially a file copy for local transport
func (t *LocalTransport) DownloadFile(ctx context.Context, remotePath, localPath string) error {
	return t.UploadFile(ctx, remotePath, localPath)
}

// ReadFile reads a local file
func (t *LocalTransport) ReadFile(ctx context.Context, path string) ([]byte, error) {
	return os.ReadFile(path)
}

// WriteFile writes to a local file
func (t *LocalTransport) WriteFile(ctx context.Context, path string, content []byte, mode os.FileMode) error {
	return os.WriteFile(path, content, mode)
}

// RemovePath removes a local file or directory
func (t *LocalTransport) RemovePath(ctx context.Context, path string) error {
	return os.RemoveAll(path)
}

// MkdirAll creates a local directory and parents
func (t *LocalTransport) MkdirAll(ctx context.Context, path string, mode os.FileMode) error {
	return os.MkdirAll(path, mode)
}

// PathExists checks if a local path exists
func (t *LocalTransport) PathExists(ctx context.Context, path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// GetWorkDir returns the current working directory
func (t *LocalTransport) GetWorkDir(ctx context.Context) (string, error) {
	return t.workDir, nil
}

// SetWorkDir changes the working directory
func (t *LocalTransport) SetWorkDir(ctx context.Context, path string) error {
	// Verify the directory exists
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("failed to stat directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}

	t.workDir = path
	return nil
}

// GetOS returns the local operating system
func (t *LocalTransport) GetOS() string {
	return runtime.GOOS
}

// Close is a no-op for local transport
func (t *LocalTransport) Close() error {
	return nil
}
