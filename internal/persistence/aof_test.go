package persistence

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAOFDisabled(t *testing.T) {
	aof, err := NewAOF("", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	aof.LogCommand([]string{"SET", "key", "value"})

	if err := aof.Sync(); err != nil {
		t.Errorf("Sync on disabled AOF should not error: %v", err)
	}
	if err := aof.Close(); err != nil {
		t.Errorf("Close on disabled AOF should not error: %v", err)
	}
}

func TestAOFIsEnabled(t *testing.T) {
	aof, _ := NewAOF("", false)
	if aof.IsEnabled() {
		t.Error("expected disabled")
	}
}

func TestAOFLogAndReplay(t *testing.T) {
	tmpDir := t.TempDir()
	aofPath := filepath.Join(tmpDir, "test.aof")

	aof, err := NewAOF(aofPath, true)
	if err != nil {
		t.Fatalf("failed to create AOF: %v", err)
	}

	aof.LogCommand([]string{"SET", "key1", "value1"})
	aof.LogCommand([]string{"SET", "key2", "value2"})
	aof.LogCommand([]string{"DEL", "key1"})

	if err := aof.Close(); err != nil {
		t.Fatalf("failed to close AOF: %v", err)
	}

	aof2, err := NewAOF(aofPath, true)
	if err != nil {
		t.Fatalf("failed to reopen AOF: %v", err)
	}
	defer aof2.Close()

	commands, err := aof2.ReadAll()
	if err != nil {
		t.Fatalf("failed to read AOF: %v", err)
	}

	if len(commands) != 3 {
		t.Fatalf("expected 3 commands, got %d", len(commands))
	}

	if commands[0][0] != "SET" || commands[0][1] != "key1" || commands[0][2] != "value1" {
		t.Errorf("command 0 mismatch: %v", commands[0])
	}
	if commands[1][0] != "SET" || commands[1][1] != "key2" || commands[1][2] != "value2" {
		t.Errorf("command 1 mismatch: %v", commands[1])
	}
	if commands[2][0] != "DEL" || commands[2][1] != "key1" {
		t.Errorf("command 2 mismatch: %v", commands[2])
	}
}

func TestAOFSync(t *testing.T) {
	tmpDir := t.TempDir()
	aofPath := filepath.Join(tmpDir, "test.aof")

	aof, err := NewAOF(aofPath, true)
	if err != nil {
		t.Fatalf("failed to create AOF: %v", err)
	}
	defer aof.Close()

	aof.LogCommand([]string{"SET", "key", "value"})

	if err := aof.Sync(); err != nil {
		t.Errorf("Sync failed: %v", err)
	}

	info, err := os.Stat(aofPath)
	if err != nil {
		t.Fatalf("failed to stat AOF file: %v", err)
	}
	if info.Size() == 0 {
		t.Error("AOF file should not be empty after sync")
	}
}

func TestAOFReadAllNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	aofPath := filepath.Join(tmpDir, "nonexistent.aof")

	os.Remove(aofPath)

	aof, err := NewAOF(aofPath, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer aof.Close()

	os.Remove(aofPath)

	commands, err := aof.ReadAll()
	if err != nil {
		t.Errorf("ReadAll on removed file should not error: %v", err)
	}
	if commands != nil {
		t.Error("expected nil commands for non-existent file")
	}
}

func TestAOFReadAllEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	aofPath := filepath.Join(tmpDir, "empty.aof")

	f, _ := os.Create(aofPath)
	f.Close()

	aof, _ := NewAOF(aofPath, true)
	defer aof.Close()

	commands, err := aof.ReadAll()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(commands) != 0 {
		t.Errorf("expected 0 commands, got %d", len(commands))
	}
}

func TestAOFFilePath(t *testing.T) {
	aof, _ := NewAOF("/tmp/test.aof", false)
	if aof.FilePath() != "/tmp/test.aof" {
		t.Errorf("expected /tmp/test.aof, got %s", aof.FilePath())
	}
}

func TestAOFLargeReplay(t *testing.T) {
	tmpDir := t.TempDir()
	aofPath := filepath.Join(tmpDir, "large.aof")

	aof, err := NewAOF(aofPath, true)
	if err != nil {
		t.Fatalf("failed to create AOF: %v", err)
	}

	commandCount := 1000
	for i := 0; i < commandCount; i++ {
		aof.LogCommand([]string{"SET", "key", "value"})
	}
	aof.Close()

	aof2, _ := NewAOF(aofPath, true)
	defer aof2.Close()

	commands, err := aof2.ReadAll()
	if err != nil {
		t.Fatalf("failed to read large AOF: %v", err)
	}
	if len(commands) != commandCount {
		t.Errorf("expected %d commands, got %d", commandCount, len(commands))
	}
}

func TestAOFBinaryData(t *testing.T) {
	tmpDir := t.TempDir()
	aofPath := filepath.Join(tmpDir, "binary.aof")

	aof, err := NewAOF(aofPath, true)
	if err != nil {
		t.Fatalf("failed to create AOF: %v", err)
	}

	aof.LogCommand([]string{"SET", "key", "hello world with spaces"})
	aof.Close()

	aof2, _ := NewAOF(aofPath, true)
	defer aof2.Close()

	commands, _ := aof2.ReadAll()
	if len(commands) != 1 {
		t.Fatalf("expected 1 command, got %d", len(commands))
	}
	if commands[0][2] != "hello world with spaces" {
		t.Errorf("expected value with spaces, got '%s'", commands[0][2])
	}
}

func TestAOFDisabledReadAll(t *testing.T) {
	aof, _ := NewAOF("", false)
	commands, err := aof.ReadAll()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if commands != nil {
		t.Error("disabled AOF ReadAll should return nil")
	}
}
