package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed hsr_fix33d.exe
var hsrFixExe []byte

//go:embed gifixversion72.exe
var giFixExe []byte

var ErrNoFix = errors.New("no fix available for this tool")

var defaultDoneMarker = []byte(`quit...`)

type fixTool struct {
	exeName    string
	data       []byte
	doneMarker []byte // waiting for input marker
	timeout    time.Duration

	mu   sync.Mutex
	path string // set after a successful extract
}

var fixTools = map[ToolID]*fixTool{
	SRMI: {exeName: "hsr_fix33d.exe", data: hsrFixExe, doneMarker: []byte("Press \"Enter\" to quit...")},
	GIMI: {exeName: "gifixversion72.exe", data: giFixExe, doneMarker: []byte("Press Enter to exit...")},
}

func hasFix(toolID ToolID) bool {
	_, ok := fixTools[toolID]
	return ok
}

// ensureExtracted writes the exe to the cache dir if needed and returns its
// path. It is safe to call concurrently and retries after a failure.
func (t *fixTool) ensureExtracted() (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.path != "" {
		return t.path, nil
	}

	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}

	// One folder per tool, then a versioned folder inside it, so a changed
	// exe never collides with an older copy that's still running (Windows
	// won't overwrite a running exe) and pruning one tool never touches
	// another's files.
	sum := sha256.Sum256(t.data)
	root := filepath.Join(cacheDir, "mod_dini", strings.TrimSuffix(t.exeName, filepath.Ext(t.exeName)))
	dir := filepath.Join(root, hex.EncodeToString(sum[:4]))
	path := filepath.Join(dir, t.exeName)

	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, t.data) {
		t.path = path
		pruneOldFixDirs(root, dir)
		return path, nil
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	// Write to a temp file, then rename, so a crash mid-write can't leave a
	// truncated exe at the final path.
	tmp, err := os.CreateTemp(dir, "fix-*.tmp")
	if err != nil {
		return "", err
	}
	_, werr := tmp.Write(t.data)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}

	t.path = path
	pruneOldFixDirs(root, dir)
	return path, nil
}

func pruneOldFixDirs(root, keep string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		d := filepath.Join(root, e.Name())
		if e.IsDir() && d != keep {
			_ = os.RemoveAll(d)
		}
	}
}

func runFix(toolID ToolID, args ...string) error {
	t, ok := fixTools[toolID]
	if !ok {
		return fmt.Errorf("%w: %v", ErrNoFix, toolID)
	}

	exePath, err := t.ensureExtracted()
	if err != nil {
		return fmt.Errorf("extracting %s: %w", t.exeName, err)
	}

	timeout := t.timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	marker := t.doneMarker
	if marker == nil {
		marker = defaultDoneMarker
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, exePath, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stdin = strings.NewReader(strings.Repeat("\n", 5))

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout // merge stderr into the same pipe

	if err := cmd.Start(); err != nil {
		return err
	}

	var log strings.Builder
	finished := false
	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		line := sc.Bytes()
		log.Write(line)
		log.WriteByte('\n')
		if bytes.Contains(line, marker) {
			finished = true
			_ = cmd.Process.Kill()
			break
		}
	}
	scanErr := sc.Err()
	if scanErr != nil && !finished {
		_ = cmd.Process.Kill()
	}

	waitErr := cmd.Wait()

	switch {
	case finished:
		return nil // we killed it, so the non-zero exit code is expected
	case ctx.Err() != nil:
		return fmt.Errorf("%s timed out: %w: %s", t.exeName, ctx.Err(), log.String())
	case scanErr != nil:
		return fmt.Errorf("%s: reading output: %w: %s", t.exeName, scanErr, log.String())
	case waitErr != nil:
		return fmt.Errorf("%s: %w: %s", t.exeName, waitErr, log.String())
	}
	return nil
}
