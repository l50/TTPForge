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

// Config holds remote connection parameters for all transport types
type Config struct {
	// Common fields
	Type TransportType `yaml:"type"` // ssh, winrm, k8s, ssm
	Name string        `yaml:"name"` // host profile name
	OS   string        `yaml:"os"`   // linux, windows, darwin

	// SSH-specific configuration
	SSH *SSHConfig `yaml:"ssh,omitempty"`

	// WinRM-specific configuration
	WinRM *WinRMConfig `yaml:"winrm,omitempty"`

	// Kubernetes-specific configuration
	K8s *K8sConfig `yaml:"k8s,omitempty"`

	// AWS SSM-specific configuration
	SSM *SSMConfig `yaml:"ssm,omitempty"`
}

// SSHConfig holds SSH connection parameters
type SSHConfig struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`                    // default 22
	User           string `yaml:"user"`
	Password       string `yaml:"password,omitempty"`      // for password auth
	PrivateKeyPath string `yaml:"key_file,omitempty"`      // path to private key
	KnownHostsFile string `yaml:"known_hosts,omitempty"`   // path to known_hosts file
	StrictHostKey  bool   `yaml:"strict_hostkey"`          // enable strict host key checking
	Timeout        int    `yaml:"timeout,omitempty"`       // connection timeout in seconds
}

// WinRMConfig holds WinRM connection parameters
type WinRMConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`               // default 5985 (HTTP) or 5986 (HTTPS)
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	UseHTTPS bool   `yaml:"https"`              // use HTTPS instead of HTTP
	Insecure bool   `yaml:"insecure"`           // skip TLS certificate validation
	Timeout  int    `yaml:"timeout,omitempty"`  // connection timeout in seconds
}

// K8sConfig holds Kubernetes connection parameters
type K8sConfig struct {
	Namespace      string `yaml:"namespace"`              // Kubernetes namespace
	PodName        string `yaml:"pod"`                    // target pod name
	ContainerName  string `yaml:"container,omitempty"`    // target container (optional)
	KubeconfigPath string `yaml:"kubeconfig,omitempty"`   // path to kubeconfig file
	Context        string `yaml:"context,omitempty"`      // kubeconfig context to use
}

// SSMConfig holds AWS Systems Manager connection parameters
type SSMConfig struct {
	InstanceID string `yaml:"instance_id"` // EC2 instance ID
	Region     string `yaml:"region"`      // AWS region
	Profile    string `yaml:"profile,omitempty"` // AWS profile name
}
