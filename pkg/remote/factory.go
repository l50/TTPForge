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
	"fmt"

	"github.com/facebookincubator/ttpforge/pkg/remote/transports"
)

// NewTransport creates a transport based on configuration.
// Returns an error if the transport type is unsupported or configuration is invalid.
func NewTransport(cfg Config) (Transport, error) {
	switch cfg.Type {
	case TransportLocal:
		return NewLocalTransport(), nil

	case TransportSSH:
		if cfg.SSH == nil {
			return nil, fmt.Errorf("SSH config is required for SSH transport")
		}
		// Set default port if not specified
		if cfg.SSH.Port == 0 {
			cfg.SSH.Port = 22
		}
		// Set default OS if not specified
		if cfg.OS == "" {
			cfg.OS = "linux"
		}
		// Convert to transports.SSHConfig to avoid circular import
		transportCfg := transports.SSHConfig{
			Host:           cfg.SSH.Host,
			Port:           cfg.SSH.Port,
			User:           cfg.SSH.User,
			Password:       cfg.SSH.Password,
			PrivateKeyPath: cfg.SSH.PrivateKeyPath,
			KnownHostsFile: cfg.SSH.KnownHostsFile,
			StrictHostKey:  cfg.SSH.StrictHostKey,
			Timeout:        cfg.SSH.Timeout,
		}
		return transports.NewSSHTransport(transportCfg, cfg.OS)

	case TransportWinRM:
		if cfg.WinRM == nil {
			return nil, fmt.Errorf("WinRM config is required for WinRM transport")
		}
		// Set default port based on HTTPS setting
		if cfg.WinRM.Port == 0 {
			if cfg.WinRM.UseHTTPS {
				cfg.WinRM.Port = 5986
			} else {
				cfg.WinRM.Port = 5985
			}
		}
		return nil, fmt.Errorf("WinRM transport not yet implemented")

	case TransportK8s:
		if cfg.K8s == nil {
			return nil, fmt.Errorf("K8s config is required for K8s transport")
		}
		// Set default namespace if not specified
		if cfg.K8s.Namespace == "" {
			cfg.K8s.Namespace = "default"
		}
		// Set default OS if not specified
		if cfg.OS == "" {
			cfg.OS = "linux"
		}
		return nil, fmt.Errorf("K8s transport not yet implemented")

	case TransportSSM:
		if cfg.SSM == nil {
			return nil, fmt.Errorf("SSM config is required for SSM transport")
		}
		// Set default OS if not specified
		if cfg.OS == "" {
			cfg.OS = "linux"
		}
		return nil, fmt.Errorf("SSM transport not yet implemented")

	default:
		return nil, fmt.Errorf("unsupported transport type: %s", cfg.Type)
	}
}
