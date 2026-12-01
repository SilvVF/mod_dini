package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

func (ms *ModService) downloadMod(ctx context.Context, mod ModSaved) error {
	log.Printf("[mod] download start mod=%s packages=%d", mod.ID, len(mod.Packs))
	start := time.Now()

	outputDir, err := ms.toolRoot(mod.ToolId)
	if err != nil {
		log.Printf("[mod] read output dir setting failed: %v", err)
		return err
	}

	var errs []error
	downloaded, skipped := 0, 0

	for _, pkg := range mod.Packs {
		// already downloaded; Err and Queued packages get (re)tried
		if pkg.State == InstallReady {
			log.Printf("[mod] skip mod=%s pkg=%s (already ready)", mod.ID, pkg.ID)
			skipped++
			continue
		}

		if err := ms.downloadPackage(ctx, mod, pkg, outputDir); err != nil {
			log.Printf("[mod] package failed mod=%s pkg=%s: %v", mod.ID, pkg.ID, err)

			ms.updatePack(mod.ID, pkg.ID, func(p *Pack) error {
				p.State = InstallErr
				return nil
			})

			errs = append(errs, fmt.Errorf("package %s: %w", pkg.ID, err))
			continue
		}
		downloaded++
	}

	log.Printf(
		"[mod] download done mod=%s ok=%d skipped=%d failed=%d took=%s",
		mod.ID, downloaded, skipped, len(errs), time.Since(start).Round(time.Millisecond),
	)
	if err = errors.Join(errs...); err != nil {
		return err
	}

	return ms.ks.SaveDefault(mod.ID)
}

func (m ModSaved) GetPackage(id string) (Pack, int, bool) {
	i := slices.IndexFunc(m.Packs, func(p Pack) bool { return p.ID == id })
	if i < 0 {
		return Pack{}, -1, false
	}
	return m.Packs[i], i, true
}

func (m ModSaved) SubmissionFileForPackage(pkg Pack) (SubmissionFile, bool) {
	i := slices.IndexFunc(m.SubmissionFiles, func(f SubmissionFile) bool {
		return f.FileID == pkg.FileID
	})

	if i < 0 {
		return SubmissionFile{}, false
	}

	return m.SubmissionFiles[i], true
}

func (ms *ModService) EmitDownloadProgress(mod ModSaved, pkg Pack, total, progress int64) bool {
	return ms.app.Event.Emit("mod-download-progress", DataProgress{
		ID:        mod.ID,
		PackageID: pkg.ID,
		State:     int(pkg.State),
		Total:     total,
		Progress:  progress,
	})
}

func (ms *ModService) downloadPackage(
	ctx context.Context,
	mod ModSaved,
	pkg Pack,
	outputDir string,
) error {
	dlLog := newProgressLogger(fmt.Sprintf("download mod=%s pkg=%s", mod.ID, pkg.ID))
	subFile, ok := mod.SubmissionFileForPackage(pkg)

	if !ok {
		return fmt.Errorf("no submission file with id %s", pkg.FileID)
	}

	log.Printf(
		"[mod] package start mod=%s pkg=%s file=%q size=%d url=%s",
		mod.ID, pkg.ID, subFile.FileName, subFile.Size, subFile.DownloadURL,
	)
	start := time.Now()

	pkg, err := ms.updatePack(mod.ID, pkg.ID, func(p *Pack) error {
		p.State = InstallDownloading
		return nil
	})
	if err != nil {
		return err
	}

	f, err := httpDownload(ctx, subFile, func(total, progress int64) {
		dlLog(total, progress)
		ms.EmitDownloadProgress(mod, pkg, total, progress)
	})

	if err != nil {
		return fmt.Errorf("download: %w", err)
	}

	defer os.Remove(f.Name())
	defer f.Close()

	pkg, err = ms.updatePack(mod.ID, pkg.ID, func(p *Pack) error {
		p.State = InstallExtracting
		return nil
	})
	if err != nil {
		return err
	}

	dst := filepath.Join(outputDir, mod.Submission.Provider, mod.Submission.SubmissionID, pkg.ID)
	relPath, err := filepath.Rel(outputDir, dst)
	if err != nil {
		return fmt.Errorf("rel path: %w", err)
	}

	log.Printf("[mod] extract start mod=%s pkg=%s dst=%s", mod.ID, pkg.ID, dst)

	err = ArchiveExtract(ExtractOptions{
		ctx:       ctx,
		archive:   f,
		dst:       dst,
		overwrite: true,
		onProgress: func(progress, total int64) {
			dlLog(total, progress)
			ms.EmitDownloadProgress(mod, pkg, total, progress)
		},
	})

	// archives does not handle rar5 or whatever so try calling 7z
	// maybe do something better if not just me using
	if err != nil && filepath.Ext(f.Name()) == ".rar" {
		f.Close()
		err = extractRarFallback(f.Name(), dst)
	}

	if err != nil {
		log.Printf("[mod] extract failed mod=%s pkg=%s, removing %s: %v", mod.ID, pkg.ID, dst, err)
		os.RemoveAll(dst)
		return fmt.Errorf("extract: %w", err)
	}

	log.Printf("[mod] running hsr fix mod=%s pkg=%s", mod.ID, pkg.ID)
	if err := runFix(mod.ToolId, "--folder", dst); err != nil {
		log.Println(err)
	}

	hash, size, err := dirMD5(dst)
	if err != nil {
		return err
	}

	pkg, err = ms.updatePack(mod.ID, pkg.ID, func(p *Pack) error {
		p.State = InstallReady
		p.Storage = StorageActive
		p.FileID = subFile.FileID
		p.SourceAddedAt = subFile.AddedAt
		p.SourceMD5 = subFile.MD5Checksum
		p.Manifest = ManifestEntry{
			RelPath: relPath,
			Size:    size,
			Hash:    hash,
		}
		return nil
	})
	// update the characters hashes for autodetection
	// todo: maybe dont do this on every pack?
	if mod.CharacterId == "" {
		ms.detectAndStoreCharacter(mod, pkg)
	} else {
		ms.learnPackHashes(mod, pkg)
	}

	log.Printf(
		"[mod] package ready mod=%s pkg=%s took=%s",
		mod.ID, pkg.ID, time.Since(start).Round(time.Millisecond),
	)
	return err
}

func extractRarFallback(src, dst string) error {
	cmd := exec.Command("7z", "x", src, "-o"+dst, "-y")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("7z: %w: %s", err, out)
	}
	return nil
}

func httpDownload(
	ctx context.Context,
	sf SubmissionFile,
	onProgress func(total, progress int64),
) (*os.File, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sf.DownloadURL, nil)
	if err != nil {
		return nil, err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	log.Printf(
		"[mod] http response file=%q status=%s content-length=%d",
		sf.FileName, res.Status, res.ContentLength,
	)

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed: %s", res.Status)
	}

	total := res.ContentLength
	if total <= 0 {
		log.Printf("[mod] content-length unknown for %q, using stored size %d", sf.FileName, sf.Size)
		total = sf.Size
	}

	tempDir := os.TempDir()
	f, err := os.CreateTemp(tempDir, "*-"+sf.FileName)
	if err != nil {
		return nil, err
	}
	log.Printf("[mod] temp file created %s", f.Name())

	cw := &countingWriter{onProgress: func(progress int64) { onProgress(total, progress) }}
	n, err := io.Copy(f, io.TeeReader(res.Body, cw))
	if err != nil {
		log.Printf("[mod] copy failed file=%q after %d bytes: %v", sf.FileName, n, err)
		f.Close()
		os.Remove(f.Name())
		return nil, err
	}
	log.Printf("[mod] downloaded file=%q bytes=%d", sf.FileName, n)

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		os.Remove(f.Name())
		return nil, err
	}

	return f, nil
}

// callback that logs at most once per 25% step.
func newProgressLogger(label string) func(total, progress int64) {
	lastStep := -1
	return func(total, progress int64) {
		if total <= 0 {
			return
		}
		step := int(progress * 4 / total) // 0..4
		if step > lastStep {
			lastStep = step
			log.Printf("[mod] %s %d%% (%d/%d)", label, step*25, progress, total)
		}
	}
}

type countingWriter struct {
	count      int64
	onProgress func(int64)
}

func (cw *countingWriter) Write(p []byte) (int, error) {
	n := len(p)
	cw.count += int64(n)
	cw.onProgress(cw.count)
	return n, nil
}

func dirMD5(root string) (sum string, size int64, err error) {
	h := md5.New()

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = strings.ToLower(filepath.ToSlash(rel)) // match your normalized RelPath

		// path goes in first, with a NUL separator so "a"+"bc" can't collide with "ab"+"c"
		io.WriteString(h, rel)
		h.Write([]byte{0})

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		n, err := io.Copy(h, f)
		if err != nil {
			return err
		}
		size += n
		h.Write([]byte{0})
		return nil
	})
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
}

func fileMD5(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := md5.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
}
