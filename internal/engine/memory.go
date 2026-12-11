package engine

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxMemoryBytes     = 64 << 10
	DefaultMemoryBytes = 16 << 10
)

// MemoryEntry is used only to import memory files written by the previous
// append-only implementation.
type MemoryEntry struct {
	Timestamp   time.Time `json:"timestamp"`
	ExecutionID string    `json:"execution_id"`
	NodeRunID   string    `json:"node_run_id"`
	Content     string    `json:"content"`
	ApprovedBy  string    `json:"approved_by"`
	Comment     string    `json:"comment,omitempty"`
}

// PipelineMemory stores one maintained Markdown document per pipeline.
type PipelineMemory struct {
	path       string
	legacyPath string
}

// NewPipelineMemory returns the memory document for pipelineName under stateDir.
func NewPipelineMemory(pipelineName string, stateDir string) (*PipelineMemory, error) {
	if !filepath.IsLocal(pipelineName) || strings.ContainsAny(pipelineName, `/\`) {
		return nil, fmt.Errorf("pipeline name %q cannot be used as a memory file name", pipelineName)
	}
	dir := filepath.Join(stateDir, "memory")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("creating memory dir: %w", err)
	}
	return &PipelineMemory{
		path:       filepath.Join(dir, pipelineName+".md"),
		legacyPath: filepath.Join(dir, pipelineName+".json"),
	}, nil
}

// Content returns the current Markdown document, or an empty string when none
// exists. A legacy JSON memory file is imported as Markdown when necessary.
func (pm *PipelineMemory) Content() (string, error) {
	var content string
	err := pm.locked(func() (err error) {
		content, err = pm.read()
		return err
	})
	return content, err
}

// Replace writes content only if the document has not changed since expectedVersion
// was read. This prevents a stale model proposal from overwriting a newer one.
func (pm *PipelineMemory) Replace(expectedVersion, content string) error {
	if !utf8.ValidString(content) {
		return fmt.Errorf("pipeline memory must contain valid UTF-8")
	}
	if len(content) > MaxMemoryBytes {
		return fmt.Errorf("pipeline memory exceeds the %d-byte limit", MaxMemoryBytes)
	}
	return pm.locked(func() error {
		current, err := pm.read()
		if err != nil {
			return err
		}
		if memoryVersion(current) != expectedVersion {
			return fmt.Errorf("pipeline memory changed while this proposal was waiting for approval; regenerate and review it against the latest memory")
		}
		return pm.write(content)
	})
}

func memoryVersion(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func (pm *PipelineMemory) locked(fn func() error) error {
	lock, err := os.OpenFile(pm.path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("opening memory lock: %w", err)
	}
	defer lock.Close()
	if err := waitLockFile(lock); err != nil {
		return fmt.Errorf("locking memory file: %w", err)
	}
	return fn()
}

func (pm *PipelineMemory) read() (string, error) {
	data, err := os.ReadFile(pm.path)
	if err == nil {
		if len(data) > MaxMemoryBytes {
			return "", fmt.Errorf("pipeline memory %s exceeds the %d-byte limit", pm.path, MaxMemoryBytes)
		}
		if !utf8.Valid(data) {
			return "", fmt.Errorf("pipeline memory %s is not valid UTF-8", pm.path)
		}
		return string(bytes.TrimSpace(data)), nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("reading memory file: %w", err)
	}
	return pm.readLegacy()
}

func (pm *PipelineMemory) readLegacy() (string, error) {
	data, err := os.ReadFile(pm.legacyPath)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("reading legacy memory file: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return "", nil
	}
	if len(data) > MaxMemoryBytes {
		return "", fmt.Errorf("legacy pipeline memory %s exceeds the %d-byte limit", pm.legacyPath, MaxMemoryBytes)
	}
	var entries []MemoryEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return "", fmt.Errorf("parsing legacy memory file %s: %w", pm.legacyPath, err)
	}
	seen := map[string]bool{}
	var notes []string
	for _, entry := range entries {
		note := strings.TrimSpace(entry.Content)
		if note == "" || seen[note] {
			continue
		}
		seen[note] = true
		notes = append(notes, note)
	}
	if len(notes) == 0 {
		return "", nil
	}
	content := "# Pipeline Memory\n\n" + strings.Join(notes, "\n\n")
	if len(content) > MaxMemoryBytes {
		return "", fmt.Errorf("imported pipeline memory exceeds the %d-byte limit", MaxMemoryBytes)
	}
	return content, nil
}

func (pm *PipelineMemory) write(content string) error {
	tmp, err := os.CreateTemp(filepath.Dir(pm.path), ".memory-*.tmp")
	if err != nil {
		return fmt.Errorf("writing memory file: %w", err)
	}
	name := tmp.Name()
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		os.Remove(name)
		return fmt.Errorf("writing memory file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return fmt.Errorf("writing memory file: %w", err)
	}
	if err := replaceFile(name, pm.path); err != nil {
		os.Remove(name)
		return fmt.Errorf("writing memory file: %w", err)
	}
	return nil
}

// replaceFile retries briefly because Windows scanners can transiently hold dst open.
func replaceFile(src, dst string) error {
	for delay := 10 * time.Millisecond; ; delay *= 2 {
		err := os.Rename(src, dst)
		if err == nil || delay > time.Second {
			return err
		}
		time.Sleep(delay)
	}
}

// MemoryStore resolves per-pipeline memory documents under a state directory.
type MemoryStore struct {
	stateDir string
}

func NewMemoryStore(stateDir string) *MemoryStore {
	return &MemoryStore{stateDir: stateDir}
}

func (ms *MemoryStore) GetMemoryContent(pipelineName string) (string, error) {
	pm, err := NewPipelineMemory(pipelineName, ms.stateDir)
	if err != nil {
		return "", err
	}
	return pm.Content()
}

func (ms *MemoryStore) ReplaceMemory(pipelineName, expectedVersion, content string) error {
	pm, err := NewPipelineMemory(pipelineName, ms.stateDir)
	if err != nil {
		return err
	}
	return pm.Replace(expectedVersion, content)
}
