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
	"context"
	"io"
	"os"
)

// Transport defines the interface for executing commands on remote systems.
// Implementations include SSH, WinRM, Kubernetes, and AWS SSM transports.
type Transport interface {
	// Connect establishes connection to the remote system
	Connect(ctx context.Context) error

	// ExecuteCommand runs a command and returns stdout, stderr, exit code
	ExecuteCommand(ctx context.Context, cmd string, stdin io.Reader) (stdout, stderr string, exitCode int, err error)

	// ExecuteScript uploads and runs a script file
	ExecuteScript(ctx context.Context, scriptPath string, args []string, stdin io.Reader) (stdout, stderr string, exitCode int, err error)

	// UploadFile copies a file from local to remote
	UploadFile(ctx context.Context, localPath, remotePath string) error

	// DownloadFile copies a file from remote to local
	DownloadFile(ctx context.Context, remotePath, localPath string) error

	// ReadFile reads remote file contents
	ReadFile(ctx context.Context, path string) ([]byte, error)

	// WriteFile writes content to remote file
	WriteFile(ctx context.Context, path string, content []byte, mode os.FileMode) error

	// RemovePath deletes a remote file or directory
	RemovePath(ctx context.Context, path string) error

	// MkdirAll creates directory and parents
	MkdirAll(ctx context.Context, path string, mode os.FileMode) error

	// PathExists checks if remote path exists
	PathExists(ctx context.Context, path string) (bool, error)

	// GetWorkDir returns current working directory on remote
	GetWorkDir(ctx context.Context) (string, error)

	// SetWorkDir changes working directory on remote
	SetWorkDir(ctx context.Context, path string) error

	// GetOS returns the remote OS (linux, windows, darwin)
	GetOS() string

	// Close terminates the connection
	Close() error
}

// TransportType identifies the connection mechanism
type TransportType string

const (
	// TransportLocal represents local execution (no remote connection)
	TransportLocal TransportType = "local"
	// TransportSSH represents SSH connection to Linux/Unix hosts
	TransportSSH TransportType = "ssh"
	// TransportWinRM represents WinRM connection to Windows hosts
	TransportWinRM TransportType = "winrm"
	// TransportK8s represents Kubernetes pod execution
	TransportK8s TransportType = "k8s"
	// TransportSSM represents AWS Systems Manager Session Manager
	TransportSSM TransportType = "ssm"
)
