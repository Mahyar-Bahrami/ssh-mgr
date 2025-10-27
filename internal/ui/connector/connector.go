package connector

import (
	"fmt"
	"os"
	"os/exec"
	"ssh-mgr/internal/config_man"
	"syscall"
)

type SSHConnector struct{}

func New() *SSHConnector {
	return &SSHConnector{}
}

// Connect establishes an SSH connection based on the server's auth method
func (c *SSHConnector) Connect(srv config_man.Server) error {
	var cmd *exec.Cmd

	switch srv.Method {
	case config_man.AuthKey:
		cmd = c.buildKeyCommand(srv)
	case config_man.AuthPassword:
		cmd = c.buildPasswordCommand(srv)
	case config_man.AuthAgent:
		cmd = c.buildAgentCommand(srv)
	default:
		return fmt.Errorf("unsupported auth method: %s", srv.Method)
	}

	// Set up interactive terminal
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command
	return cmd.Run()
}

func (c *SSHConnector) buildKeyCommand(srv config_man.Server) *exec.Cmd {
	args := []string{
		"-i", srv.KeyPath,
		"-p", fmt.Sprintf("%d", srv.Port),
		fmt.Sprintf("%s@%s", srv.User, srv.Host),
	}
	return exec.Command("ssh", args...)
}

func (c *SSHConnector) buildPasswordCommand(srv config_man.Server) *exec.Cmd {
	// sshpass -p 'password' ssh -p port user@host
	args := []string{
		"-p", srv.Password,
		"ssh",
		"-p", fmt.Sprintf("%d", srv.Port),
		fmt.Sprintf("%s@%s", srv.User, srv.Host),
	}
	return exec.Command("sshpass", args...)
}

func (c *SSHConnector) buildAgentCommand(srv config_man.Server) *exec.Cmd {
	// Just use ssh agent (no special flags needed)
	args := []string{
		"-p", fmt.Sprintf("%d", srv.Port),
		fmt.Sprintf("%s@%s", srv.User, srv.Host),
	}
	return exec.Command("ssh", args...)
}

// ConnectWithExec uses syscall.Exec to replace the current process with SSH
// This gives a cleaner experience (no extra process wrapper)
func (c *SSHConnector) ConnectWithExec(srv config_man.Server) error {
	var binary string
	var args []string

	switch srv.Method {
	case config_man.AuthKey:
		binary = "ssh"
		args = []string{
			"ssh",
			"-i", srv.KeyPath,
			"-p", fmt.Sprintf("%d", srv.Port),
			fmt.Sprintf("%s@%s", srv.User, srv.Host),
		}
	case config_man.AuthPassword:
		binary = "sshpass"
		args = []string{
			"sshpass",
			"-p", srv.Password,
			"ssh",
			"-p", fmt.Sprintf("%d", srv.Port),
			fmt.Sprintf("%s@%s", srv.User, srv.Host),
		}
	case config_man.AuthAgent:
		binary = "ssh"
		args = []string{
			"ssh",
			"-p", fmt.Sprintf("%d", srv.Port),
			fmt.Sprintf("%s@%s", srv.User, srv.Host),
		}
	default:
		return fmt.Errorf("unsupported auth method: %s", srv.Method)
	}

	// Find the binary path
	binaryPath, err := exec.LookPath(binary)
	if err != nil {
		return fmt.Errorf("binary %s not found: %w", binary, err)
	}

	// Replace current process with SSH
	return syscall.Exec(binaryPath, args, os.Environ())
}
