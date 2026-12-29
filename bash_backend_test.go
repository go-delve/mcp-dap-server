package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBashBackendLaunchArgs(t *testing.T) {
	t.Run("source mode with explicit paths", func(t *testing.T) {
		backend := &bashBackend{
			bashPath:   "/usr/bin/bash",
			catPath:    "/usr/bin/cat",
			mkfifoPath: "/usr/bin/mkfifo",
			pkillPath:  "/usr/bin/pkill",
		}
		args, err := backend.LaunchArgs("source", "/path/to/script.sh", true, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if args["type"] != "bashdb" {
			t.Errorf("expected type 'bashdb', got: %v", args["type"])
		}
		if args["program"] != "/path/to/script.sh" {
			t.Errorf("expected program '/path/to/script.sh', got: %v", args["program"])
		}
		if args["pathBash"] != "/usr/bin/bash" {
			t.Errorf("expected pathBash '/usr/bin/bash', got: %v", args["pathBash"])
		}
		if args["pathCat"] != "/usr/bin/cat" {
			t.Errorf("expected pathCat '/usr/bin/cat', got: %v", args["pathCat"])
		}
		if args["pathMkfifo"] != "/usr/bin/mkfifo" {
			t.Errorf("expected pathMkfifo '/usr/bin/mkfifo', got: %v", args["pathMkfifo"])
		}
		if args["pathPkill"] != "/usr/bin/pkill" {
			t.Errorf("expected pathPkill '/usr/bin/pkill', got: %v", args["pathPkill"])
		}
		if args["terminalKind"] != "debugConsole" {
			t.Errorf("expected terminalKind 'debugConsole', got: %v", args["terminalKind"])
		}
		if args["stopOnEntry"] != true {
			t.Errorf("expected stopOnEntry true, got: %v", args["stopOnEntry"])
		}
		if _, ok := args["args"]; ok {
			t.Error("expected no args key when programArgs is nil")
		}
	})

	t.Run("binary mode with default paths and args", func(t *testing.T) {
		backend := &bashBackend{}
		args, err := backend.LaunchArgs("binary", "/path/to/script.sh", false, []string{"--flag", "value"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if args["pathBash"] != "/bin/bash" {
			t.Errorf("expected default pathBash '/bin/bash', got: %v", args["pathBash"])
		}
		if args["pathCat"] != "cat" {
			t.Errorf("expected default pathCat 'cat', got: %v", args["pathCat"])
		}
		if args["pathMkfifo"] != "mkfifo" {
			t.Errorf("expected default pathMkfifo 'mkfifo', got: %v", args["pathMkfifo"])
		}
		if args["pathPkill"] != "pkill" {
			t.Errorf("expected default pathPkill 'pkill', got: %v", args["pathPkill"])
		}
		if _, ok := args["stopOnEntry"]; ok {
			t.Error("expected no stopOnEntry key when false")
		}
		programArgs, ok := args["args"].([]string)
		if !ok {
			t.Fatalf("expected args to be []string, got: %T", args["args"])
		}
		if len(programArgs) != 2 || programArgs[0] != "--flag" || programArgs[1] != "value" {
			t.Errorf("unexpected args: %v", programArgs)
		}
	})

	t.Run("unsupported mode", func(t *testing.T) {
		backend := &bashBackend{}
		_, err := backend.LaunchArgs("attach", "/path/to/script.sh", false, nil)
		if err == nil {
			t.Error("expected error for unsupported mode")
		}
	})
}

func TestBashBackendUnsupportedModes(t *testing.T) {
	backend := &bashBackend{}
	if _, err := backend.CoreArgs("/path/to/program", "/path/to/core"); err == nil || !strings.Contains(err.Error(), "core dump") {
		t.Errorf("expected core dump error, got: %v", err)
	}
	if _, err := backend.AttachArgs(12345, "", false); err == nil || !strings.Contains(err.Error(), "attach") {
		t.Errorf("expected attach error, got: %v", err)
	}
	if backend.CoreRequestType() != "launch" {
		t.Errorf("expected CoreRequestType 'launch', got: %s", backend.CoreRequestType())
	}
}

func TestBashBackendMetadata(t *testing.T) {
	backend := &bashBackend{}
	if backend.AdapterID() != "bashdb" {
		t.Errorf("expected 'bashdb', got: %s", backend.AdapterID())
	}
	if backend.TransportMode() != "stdio" {
		t.Errorf("expected 'stdio', got: %s", backend.TransportMode())
	}
	if backend.LaunchAfterConfiguration() {
		t.Error("expected LaunchAfterConfiguration to be false")
	}
	stdout, stdin := backend.StdioPipes()
	if stdout != nil || stdin != nil {
		t.Error("expected nil pipes before Spawn")
	}
}

func TestBashBackendSpawnValidation(t *testing.T) {
	t.Run("missing adapterPath", func(t *testing.T) {
		backend := &bashBackend{}
		_, _, err := backend.Spawn(":0", io.Discard)
		if err == nil || !strings.Contains(err.Error(), "bashAdapterPath is required") {
			t.Errorf("expected missing adapterPath error, got: %v", err)
		}
	})

	t.Run("nonexistent adapterPath", func(t *testing.T) {
		backend := &bashBackend{adapterPath: filepath.Join(t.TempDir(), "missing.js")}
		_, _, err := backend.Spawn(":0", io.Discard)
		if err == nil || !strings.Contains(err.Error(), "invalid bashAdapterPath") {
			t.Errorf("expected invalid adapterPath error, got: %v", err)
		}
	})

	t.Run("directory adapterPath", func(t *testing.T) {
		backend := &bashBackend{adapterPath: t.TempDir()}
		_, _, err := backend.Spawn(":0", io.Discard)
		if err == nil || !strings.Contains(err.Error(), "directory") {
			t.Errorf("expected directory adapterPath error, got: %v", err)
		}
	})

	t.Run("nonexistent nodePath", func(t *testing.T) {
		adapter := filepath.Join(t.TempDir(), "bashDebug.js")
		if err := os.WriteFile(adapter, []byte(""), 0o600); err != nil {
			t.Fatalf("write dummy adapter: %v", err)
		}
		backend := &bashBackend{
			adapterPath: adapter,
			nodePath:    filepath.Join(t.TempDir(), "no-such-node"),
		}
		_, _, err := backend.Spawn(":0", io.Discard)
		if err == nil || !strings.Contains(err.Error(), "failed to start bash-debug-adapter") {
			t.Errorf("expected start failure error, got: %v", err)
		}
	})
}

func TestDebugSelectsBashValidation(t *testing.T) {
	ds := &debuggerSession{
		logWriter:         io.Discard,
		debugSessionState: newDebugSessionState(),
	}
	scriptPath := filepath.Join("testdata", "bash", "hello.sh")

	t.Run("missing bashAdapterPath", func(t *testing.T) {
		_, _, err := ds.debug(context.Background(), nil, DebugParams{
			Mode:     "source",
			Path:     scriptPath,
			Debugger: "bash",
		})
		if err == nil || !strings.Contains(err.Error(), "bashAdapterPath is required") {
			t.Errorf("expected bashAdapterPath error, got: %v", err)
		}
	})

	t.Run("core mode rejected for bash", func(t *testing.T) {
		_, _, err := ds.debug(context.Background(), nil, DebugParams{
			Mode:            "core",
			Path:            scriptPath,
			CoreFilePath:    "/tmp/fake.core",
			Debugger:        "bash",
			BashAdapterPath: scriptPath,
		})
		if err == nil || !strings.Contains(err.Error(), "does not support core dump") {
			t.Errorf("expected core dump unsupported error, got: %v", err)
		}
	})

	t.Run("attach mode rejected for bash", func(t *testing.T) {
		_, _, err := ds.debug(context.Background(), nil, DebugParams{
			Mode:            "attach",
			ProcessID:       12345,
			Debugger:        "bash",
			BashAdapterPath: scriptPath,
		})
		if err == nil || !strings.Contains(err.Error(), "does not support attach") {
			t.Errorf("expected attach unsupported error, got: %v", err)
		}
	})
}
