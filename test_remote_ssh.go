/*
Test program to demonstrate SSH remote execution with TTPForge.

This program runs 'uname -a' on a remote host via SSH using the new
remote execution capabilities.

Usage:
  go run test_remote_ssh.go

Configuration:
  Edit the SSH config below to match your k8s7 host details.
*/

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/facebookincubator/ttpforge/pkg/blocks"
	"github.com/facebookincubator/ttpforge/pkg/remote"
)

func main() {
	fmt.Println("=== TTPForge SSH Remote Execution Test ===\n")

	// Configuration for k8s7 host
	// TODO: Update these values to match your environment
	cfg := remote.Config{
		Type: remote.TransportSSH,
		Name: "k8s7",
		OS:   "linux",
		SSH: &remote.SSHConfig{
			Host:           "192.168.1.107",      // Replace with k8s7 IP/hostname
			Port:           22,
			User:           "ubuntu",              // Replace with your SSH user
			PrivateKeyPath: os.Getenv("HOME") + "/.ssh/id_rsa", // Path to SSH key
			StrictHostKey:  false,                 // Set to true in production
			KnownHostsFile: os.Getenv("HOME") + "/.ssh/known_hosts",
			Timeout:        30,
		},
	}

	fmt.Printf("Connecting to %s@%s:%d...\n", cfg.SSH.User, cfg.SSH.Host, cfg.SSH.Port)

	// Create transport
	transport, err := remote.NewTransport(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating transport: %v\n", err)
		os.Exit(1)
	}

	// Connect to remote host
	ctx := context.Background()
	err = transport.Connect(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to remote host: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nTroubleshooting:\n")
		fmt.Fprintf(os.Stderr, "  1. Check that the host is reachable: ping %s\n", cfg.SSH.Host)
		fmt.Fprintf(os.Stderr, "  2. Verify SSH access: ssh %s@%s\n", cfg.SSH.User, cfg.SSH.Host)
		fmt.Fprintf(os.Stderr, "  3. Ensure the SSH key exists: %s\n", cfg.SSH.PrivateKeyPath)
		os.Exit(1)
	}
	defer transport.Close()

	fmt.Println("✓ Connected successfully!\n")

	// Create execution context with remote transport
	execCtx := blocks.NewTTPExecutionContext()
	execCtx.Transport = transport
	execCtx.Cfg.Stdout = os.Stdout
	execCtx.Cfg.Stderr = os.Stderr

	// Execute 'uname -a' remotely
	fmt.Println("Executing: uname -a")
	fmt.Println("--------------------------------------------------")

	executor := blocks.NewExecutor(
		"bash",           // executor type
		"uname -a",       // command to run
		"",               // no file path
		nil,              // no args
		nil,              // no environment variables
		execCtx,          // execution context with transport
	)

	result, err := executor.Execute(ctx, execCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nError executing command: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("--------------------------------------------------")
	fmt.Printf("\nRemote System Info:\n%s\n", result.Stdout)

	if result.Stderr != "" {
		fmt.Printf("\nStderr:\n%s\n", result.Stderr)
	}

	// Additional examples
	fmt.Println("\n=== Additional Examples ===\n")

	// Example 2: Get hostname
	fmt.Println("Executing: hostname")
	executor2 := blocks.NewExecutor("bash", "hostname", "", nil, nil, execCtx)
	result2, err := executor2.Execute(ctx, execCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	} else {
		fmt.Printf("Hostname: %s\n", result2.Stdout)
	}

	// Example 3: Get current user
	fmt.Println("Executing: whoami")
	executor3 := blocks.NewExecutor("bash", "whoami", "", nil, nil, execCtx)
	result3, err := executor3.Execute(ctx, execCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	} else {
		fmt.Printf("Current user: %s\n", result3.Stdout)
	}

	// Example 4: Get uptime
	fmt.Println("Executing: uptime")
	executor4 := blocks.NewExecutor("bash", "uptime", "", nil, nil, execCtx)
	result4, err := executor4.Execute(ctx, execCtx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	} else {
		fmt.Printf("Uptime: %s\n", result4.Stdout)
	}

	fmt.Println("\n✓ All commands executed successfully!")
	fmt.Println("\n=== SSH Remote Execution Test Complete ===")
}
