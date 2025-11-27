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

package transports

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// SSHConfig holds SSH connection parameters
// This is defined here to avoid circular imports with the remote package
type SSHConfig struct {
	Host           string
	Port           int
	User           string
	Password       string
	PrivateKeyPath string
	KnownHostsFile string
	StrictHostKey  bool
	Timeout        int
}

// SSHTransport implements the Transport interface for SSH connections
type SSHTransport struct {
	config  *SSHConfig
	osType  string
	client  *ssh.Client
	workDir string
}

// NewSSHTransport creates a new SSH transport
func NewSSHTransport(cfg SSHConfig, osType string) (*SSHTransport, error) {
	return &SSHTransport{
		config:  &cfg,
		osType:  osType,
		workDir: "/", // Default, will be updated on first GetWorkDir
	}, nil
}

// Connect establishes SSH connection to the remote host
func (t *SSHTransport) Connect(ctx context.Context) error {
	// Build authentication methods
	var authMethods []ssh.AuthMethod

	// Private key authentication
	if t.config.PrivateKeyPath != "" {
		key, err := os.ReadFile(t.config.PrivateKeyPath)
		if err != nil {
			return fmt.Errorf("failed to read private key: %w", err)
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return fmt.Errorf("failed to parse private key: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}

	// Password authentication
	if t.config.Password != "" {
		authMethods = append(authMethods, ssh.Password(t.config.Password))
	}

	if len(authMethods) == 0 {
		return fmt.Errorf("no authentication method provided (need private key or password)")
	}

	// Build SSH client config
	sshConfig := &ssh.ClientConfig{
		User: t.config.User,
		Auth: authMethods,
	}

	// Set timeout
	if t.config.Timeout > 0 {
		sshConfig.Timeout = time.Duration(t.config.Timeout) * time.Second
	} else {
		sshConfig.Timeout = 30 * time.Second // default timeout
	}

	// Host key verification
	if t.config.StrictHostKey && t.config.KnownHostsFile != "" {
		hostKeyCallback, err := knownhosts.New(t.config.KnownHostsFile)
		if err != nil {
			return fmt.Errorf("failed to load known_hosts: %w", err)
		}
		sshConfig.HostKeyCallback = hostKeyCallback
	} else {
		// InsecureIgnoreHostKey should only be used in development/testing
		sshConfig.HostKeyCallback = ssh.InsecureIgnoreHostKey()
	}

	// Connect to remote host
	addr := fmt.Sprintf("%s:%d", t.config.Host, t.config.Port)
	client, err := ssh.Dial("tcp", addr, sshConfig)
	if err != nil {
		return fmt.Errorf("failed to connect via SSH to %s: %w", addr, err)
	}

	t.client = client

	// Get initial working directory
	stdout, _, _, err := t.ExecuteCommand(ctx, "pwd", nil)
	if err == nil && stdout != "" {
		t.workDir = strings.TrimSpace(stdout)
	}

	return nil
}

// ExecuteCommand runs a command on the remote host
func (t *SSHTransport) ExecuteCommand(ctx context.Context, cmd string, stdin io.Reader) (stdout, stderr string, exitCode int, err error) {
	if t.client == nil {
		return "", "", -1, fmt.Errorf("SSH client not connected")
	}

	session, err := t.client.NewSession()
	if err != nil {
		return "", "", -1, fmt.Errorf("failed to create SSH session: %w", err)
	}
	defer session.Close()

	// Set up stdout and stderr capture
	var stdoutBuf, stderrBuf bytes.Buffer
	session.Stdout = &stdoutBuf
	session.Stderr = &stderrBuf

	// Set stdin if provided
	if stdin != nil {
		session.Stdin = stdin
	}

	// Change to working directory and execute command
	fullCmd := cmd
	if t.workDir != "" && t.workDir != "/" {
		fullCmd = fmt.Sprintf("cd %s && %s", t.workDir, cmd)
	}

	// Run command with context cancellation support
	errChan := make(chan error, 1)
	go func() {
		errChan <- session.Run(fullCmd)
	}()

	select {
	case <-ctx.Done():
		session.Signal(ssh.SIGKILL)
		<-errChan // Wait for command to finish
		return "", "", -1, ctx.Err()
	case err := <-errChan:
		stdout = stdoutBuf.String()
		stderr = stderrBuf.String()

		if err != nil {
			if exitErr, ok := err.(*ssh.ExitError); ok {
				return stdout, stderr, exitErr.ExitStatus(), nil
			}
			return stdout, stderr, -1, err
		}

		return stdout, stderr, 0, nil
	}
}

// ExecuteScript uploads a script and executes it on the remote host
func (t *SSHTransport) ExecuteScript(ctx context.Context, scriptPath string, args []string, stdin io.Reader) (stdout, stderr string, exitCode int, err error) {
	// Read script content
	scriptContent, err := os.ReadFile(scriptPath)
	if err != nil {
		return "", "", -1, fmt.Errorf("failed to read script file: %w", err)
	}

	// Generate remote temp path
	remoteTempPath := fmt.Sprintf("/tmp/ttpforge_script_%d", time.Now().UnixNano())

	// Upload script
	err = t.WriteFile(ctx, remoteTempPath, scriptContent, 0755)
	if err != nil {
		return "", "", -1, fmt.Errorf("failed to upload script: %w", err)
	}

	// Clean up script after execution
	defer t.RemovePath(ctx, remoteTempPath)

	// Build command with arguments
	cmdParts := []string{remoteTempPath}
	cmdParts = append(cmdParts, args...)
	cmd := strings.Join(cmdParts, " ")

	// Execute script
	return t.ExecuteCommand(ctx, cmd, stdin)
}

// UploadFile copies a local file to the remote host via SFTP
func (t *SSHTransport) UploadFile(ctx context.Context, localPath, remotePath string) error {
	if t.client == nil {
		return fmt.Errorf("SSH client not connected")
	}

	// Open SFTP session
	sftpClient, err := sftp.NewClient(t.client)
	if err != nil {
		return fmt.Errorf("failed to create SFTP client: %w", err)
	}
	defer sftpClient.Close()

	// Read local file
	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer localFile.Close()

	// Get local file info for permissions
	localInfo, err := localFile.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat local file: %w", err)
	}

	// Create remote directories if needed
	remoteDir := filepath.Dir(remotePath)
	if remoteDir != "." && remoteDir != "/" {
		err = sftpClient.MkdirAll(remoteDir)
		if err != nil {
			return fmt.Errorf("failed to create remote directory: %w", err)
		}
	}

	// Create remote file
	remoteFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create remote file: %w", err)
	}
	defer remoteFile.Close()

	// Copy content
	_, err = io.Copy(remoteFile, localFile)
	if err != nil {
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	// Set permissions
	err = sftpClient.Chmod(remotePath, localInfo.Mode())
	if err != nil {
		// Non-fatal - log and continue
		fmt.Fprintf(os.Stderr, "Warning: failed to set remote file permissions: %v\n", err)
	}

	return nil
}

// DownloadFile copies a remote file to the local host via SFTP
func (t *SSHTransport) DownloadFile(ctx context.Context, remotePath, localPath string) error {
	if t.client == nil {
		return fmt.Errorf("SSH client not connected")
	}

	// Open SFTP session
	sftpClient, err := sftp.NewClient(t.client)
	if err != nil {
		return fmt.Errorf("failed to create SFTP client: %w", err)
	}
	defer sftpClient.Close()

	// Open remote file
	remoteFile, err := sftpClient.Open(remotePath)
	if err != nil {
		return fmt.Errorf("failed to open remote file: %w", err)
	}
	defer remoteFile.Close()

	// Create local directories if needed
	localDir := filepath.Dir(localPath)
	if localDir != "." {
		err = os.MkdirAll(localDir, 0755)
		if err != nil {
			return fmt.Errorf("failed to create local directory: %w", err)
		}
	}

	// Create local file
	localFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %w", err)
	}
	defer localFile.Close()

	// Copy content
	_, err = io.Copy(localFile, remoteFile)
	if err != nil {
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	return nil
}

// ReadFile reads a remote file's contents
func (t *SSHTransport) ReadFile(ctx context.Context, path string) ([]byte, error) {
	if t.client == nil {
		return nil, fmt.Errorf("SSH client not connected")
	}

	// Open SFTP session
	sftpClient, err := sftp.NewClient(t.client)
	if err != nil {
		return nil, fmt.Errorf("failed to create SFTP client: %w", err)
	}
	defer sftpClient.Close()

	// Open and read file
	remoteFile, err := sftpClient.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open remote file: %w", err)
	}
	defer remoteFile.Close()

	content, err := io.ReadAll(remoteFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read remote file: %w", err)
	}

	return content, nil
}

// WriteFile writes content to a remote file
func (t *SSHTransport) WriteFile(ctx context.Context, path string, content []byte, mode os.FileMode) error {
	if t.client == nil {
		return fmt.Errorf("SSH client not connected")
	}

	// Open SFTP session
	sftpClient, err := sftp.NewClient(t.client)
	if err != nil {
		return fmt.Errorf("failed to create SFTP client: %w", err)
	}
	defer sftpClient.Close()

	// Create remote directories if needed
	remoteDir := filepath.Dir(path)
	if remoteDir != "." && remoteDir != "/" {
		err = sftpClient.MkdirAll(remoteDir)
		if err != nil {
			return fmt.Errorf("failed to create remote directory: %w", err)
		}
	}

	// Create remote file
	remoteFile, err := sftpClient.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create remote file: %w", err)
	}
	defer remoteFile.Close()

	// Write content
	_, err = remoteFile.Write(content)
	if err != nil {
		return fmt.Errorf("failed to write remote file: %w", err)
	}

	// Set permissions
	err = sftpClient.Chmod(path, mode)
	if err != nil {
		return fmt.Errorf("failed to set file permissions: %w", err)
	}

	return nil
}

// RemovePath removes a file or directory on the remote host
func (t *SSHTransport) RemovePath(ctx context.Context, path string) error {
	// Use rm -rf for simplicity (works for both files and directories)
	_, stderr, exitCode, err := t.ExecuteCommand(ctx, fmt.Sprintf("rm -rf %s", path), nil)
	if err != nil {
		return err
	}
	if exitCode != 0 {
		return fmt.Errorf("failed to remove path: %s", stderr)
	}
	return nil
}

// MkdirAll creates a directory and all parent directories
func (t *SSHTransport) MkdirAll(ctx context.Context, path string, mode os.FileMode) error {
	// Convert mode to octal string for mkdir -m
	modeStr := fmt.Sprintf("%04o", mode)
	_, stderr, exitCode, err := t.ExecuteCommand(ctx, fmt.Sprintf("mkdir -m %s -p %s", modeStr, path), nil)
	if err != nil {
		return err
	}
	if exitCode != 0 {
		return fmt.Errorf("failed to create directory: %s", stderr)
	}
	return nil
}

// PathExists checks if a path exists on the remote host
func (t *SSHTransport) PathExists(ctx context.Context, path string) (bool, error) {
	_, _, exitCode, err := t.ExecuteCommand(ctx, fmt.Sprintf("test -e %s", path), nil)
	if err != nil {
		return false, err
	}
	return exitCode == 0, nil
}

// GetWorkDir returns the current working directory on the remote host
func (t *SSHTransport) GetWorkDir(ctx context.Context) (string, error) {
	return t.workDir, nil
}

// SetWorkDir changes the working directory for future commands
func (t *SSHTransport) SetWorkDir(ctx context.Context, path string) error {
	// Verify directory exists
	exists, err := t.PathExists(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to check if directory exists: %w", err)
	}
	if !exists {
		return fmt.Errorf("directory does not exist: %s", path)
	}

	// Verify it's actually a directory
	_, _, exitCode, err := t.ExecuteCommand(ctx, fmt.Sprintf("test -d %s", path), nil)
	if err != nil {
		return err
	}
	if exitCode != 0 {
		return fmt.Errorf("path is not a directory: %s", path)
	}

	t.workDir = path
	return nil
}

// GetOS returns the remote operating system
func (t *SSHTransport) GetOS() string {
	return t.osType
}

// Close terminates the SSH connection
func (t *SSHTransport) Close() error {
	if t.client != nil {
		return t.client.Close()
	}
	return nil
}
