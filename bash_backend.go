package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

// bashBackend implements DebuggerBackend for Bash scripts via the
// vscode-bash-debug DAP adapter (Node.js). Communicates over stdio.
type bashBackend struct {
	nodePath    string
	adapterPath string
	bashPath    string
	catPath     string
	mkfifoPath  string
	pkillPath   string
	stdin       io.WriteCloser
	stdout      io.ReadCloser
}

var _ DebuggerBackend = (*bashBackend)(nil)

// Spawn starts the vscode-bash-debug adapter over stdio.
// Unlike TCP-based backends, there is no listen address; the process
// communicates via stdin/stdout pipes.
func (b *bashBackend) Spawn(_ string, stderrWriter io.Writer) (*exec.Cmd, string, error) {
	if b.adapterPath == "" {
		return nil, "", fmt.Errorf("bashAdapterPath is required (path to vscode-bash-debug's out/bashDebug.js)")
	}
	info, err := os.Stat(b.adapterPath)
	if err != nil {
		return nil, "", fmt.Errorf("invalid bashAdapterPath %q: %w", b.adapterPath, err)
	}
	if info.IsDir() {
		return nil, "", fmt.Errorf("invalid bashAdapterPath %q: path is a directory", b.adapterPath)
	}

	nodePath := b.nodePath
	if nodePath == "" {
		nodePath = "node"
	}

	cmd := exec.Command(nodePath, b.adapterPath)
	cmd.Stderr = stderrWriter

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, "", fmt.Errorf("failed to create stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, "", fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	b.stdin = stdin
	b.stdout = stdout

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		b.stdin = nil
		b.stdout = nil
		return nil, "", fmt.Errorf("failed to start bash-debug-adapter: %w (is Node.js and vscode-bash-debug installed?)", err)
	}

	return cmd, "", nil
}

// TransportMode returns "stdio" because vscode-bash-debug communicates over
// process stdin/stdout.
func (b *bashBackend) TransportMode() string {
	return "stdio"
}

// StdioPipes returns the captured stdout and stdin pipes from Spawn.
func (b *bashBackend) StdioPipes() (stdout io.ReadCloser, stdin io.WriteCloser) {
	return b.stdout, b.stdin
}

// LaunchAfterConfiguration returns false because vscode-bash-debug emits
// initialized after receiving launch.
func (b *bashBackend) LaunchAfterConfiguration() bool {
	return false
}

// AdapterID returns "bashdb" for the vscode-bash-debug adapter.
func (b *bashBackend) AdapterID() string {
	return "bashdb"
}

// LaunchArgs builds the vscode-bash-debug argument map for a DAP LaunchRequest.
func (b *bashBackend) LaunchArgs(mode, programPath string, stopOnEntry bool, programArgs []string) (map[string]any, error) {
	if mode != "source" && mode != "binary" {
		return nil, fmt.Errorf("unsupported launch mode for bash: %s (use 'source' or 'binary')", mode)
	}

	bashPath := b.bashPath
	if bashPath == "" {
		bashPath = "/bin/bash"
	}
	catPath := b.catPath
	if catPath == "" {
		catPath = "cat"
	}
	mkfifoPath := b.mkfifoPath
	if mkfifoPath == "" {
		mkfifoPath = "mkfifo"
	}
	pkillPath := b.pkillPath
	if pkillPath == "" {
		pkillPath = "pkill"
	}

	args := map[string]any{
		"type":         "bashdb",
		"program":      programPath,
		"pathBash":     bashPath,
		"pathCat":      catPath,
		"pathMkfifo":   mkfifoPath,
		"pathPkill":    pkillPath,
		"terminalKind": "debugConsole",
	}
	if stopOnEntry {
		args["stopOnEntry"] = true
	}
	if len(programArgs) > 0 {
		args["args"] = programArgs
	}
	return args, nil
}

// CoreRequestType returns "launch" (core dumps are unsupported for Bash).
func (b *bashBackend) CoreRequestType() string {
	return "launch"
}

// CoreArgs returns an error because Bash does not support core dump debugging.
func (b *bashBackend) CoreArgs(_, _ string) (map[string]any, error) {
	return nil, fmt.Errorf("bash backend does not support core dump debugging")
}

// AttachArgs returns an error because vscode-bash-debug does not support attach mode.
func (b *bashBackend) AttachArgs(_ int, _ string, _ bool) (map[string]any, error) {
	return nil, fmt.Errorf("bash backend does not support attach mode")
}
