package main

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"sync"
	"time"

	"go.etcd.io/bbolt"
)

const (
	EventModUpdateChanged = "mod-update:changed" // data: ModUpdate
	EventModUpdateDeleted = "mod-update:deleted" // data: mod id (string)
)

const (
	EventUpdatesCheckStarted  = "updates-check:started"
	EventUpdatesCheckFinished = "updates-check:finished"
)

var updatesBucket = []byte("updates")

func cleanModUpdates(tx *bbolt.Tx, modId string) error {
	b := tx.Bucket(updatesBucket)
	if b == nil {
		return nil
	}
	return b.Delete([]byte(modId))
}

func (ms *ModService) CheckUpdate(modId string) (ModUpdate, error) {
	ctx, cancel := context.WithTimeout(ms.app.Context(), 30*time.Second)
	defer cancel()
	return ms.runUpdateCheck(ctx, modId)
}

func (ms *ModService) CheckAllUpdates() error {
	mods, err := ms.Initial()
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(mods))
	for id := range mods {
		ids = append(ids, id)
	}
	ms.runUpdates(ms.app.Context(), ids)
	return nil
}

func (ms *ModService) runUpdates(ctx context.Context, ids []string) bool {
	if !ms.checkingUpdates.CompareAndSwap(false, true) {
		return false
	}
	defer ms.checkingUpdates.Store(false)

	ms.app.Event.Emit(EventUpdatesCheckStarted, nil)
	defer ms.app.Event.Emit(EventUpdatesCheckFinished, nil)

	const maxConcurrency = 4
	sem := make(chan struct{}, maxConcurrency)
	var wg sync.WaitGroup

loop:
	for _, id := range ids {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			break loop
		}
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			defer func() { <-sem }()
			if _, err := ms.runUpdateCheck(ctx, id); err != nil {
				log.Println(err)
			}
		}(id)
	}
	wg.Wait()
	return true
}

func (ms *ModService) saveUpdate(mu ModUpdate) error {
	return ms.db.Update(func(tx *bbolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(updatesBucket)
		if err != nil {
			return err
		}
		if len(mu.Updates) == 0 {
			return b.Delete([]byte(mu.ModID))
		}
		data, err := json.Marshal(mu)
		if err != nil {
			return err
		}
		return b.Put([]byte(mu.ModID), data)
	})
}

func canCheckUpdates(mod ModSaved) bool {
	if mod.Submission.Provider == "" || mod.Submission.Provider == "local" || mod.Submission.SubmissionID == "" {
		return false
	}
	for _, p := range mod.Packs {
		if p.State != InstallReady {
			return false
		}
	}
	return true
}

func (ms *ModService) applyPage(mod ModSaved, page SubmissionPage) (ModUpdate, error) {
	mu := ModUpdate{
		ModID:     mod.ID,
		CheckedAt: time.Now().Unix(),
		Updates:   diffFiles(mod.Packs, page.SubmissionFiles),
	}
	if err := ms.saveUpdate(mu); err != nil {
		return ModUpdate{}, err
	}

	if len(mu.Updates) == 0 {
		ms.app.Event.Emit(EventModUpdateDeleted, mod.ID)
	} else {
		ms.app.Event.Emit(EventModUpdateChanged, mu)
	}
	return mu, nil
}

func (ms *ModService) runUpdateCheck(ctx context.Context, modId string) (ModUpdate, error) {
	v, err, _ := ms.updateFlight.Do(modId, func() (any, error) {
		mod, err := ms.getMod(modId)
		if err != nil {
			return ModUpdate{}, err
		}
		if !canCheckUpdates(mod) {
			return ModUpdate{ModID: modId}, nil
		}

		provider, err := ms.providers.Get(mod.Submission.Provider)
		if err != nil {
			return ModUpdate{}, err
		}
		page, err := provider.Page(ctx, mod.Submission.SubmissionID)
		if err != nil {
			return ModUpdate{}, err
		}
		return ms.applyPage(mod, page)
	})
	if err != nil {
		return ModUpdate{}, err
	}
	return v.(ModUpdate), nil
}

func (ms *ModService) LoadUpdates() (map[string]ModUpdate, error) {
	out := map[string]ModUpdate{}
	err := ms.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(updatesBucket)
		if b == nil {
			return nil
		}
		return b.ForEach(func(k, v []byte) error {
			var mu ModUpdate
			if err := json.Unmarshal(v, &mu); err != nil {
				return nil // skip corrupt entry, it's only a cache
			}
			out[string(k)] = mu
			return nil
		})
	})
	return out, err
}

func diffFiles(packs []Pack, remote []SubmissionFile) []PackUpdate {
	byFile := make(map[string]SubmissionFile, len(remote))
	for _, f := range remote {
		byFile[f.FileID] = f
	}

	var out []PackUpdate
	seen := make(map[string]bool, len(packs))

	for _, p := range packs {
		seen[p.FileID] = true
		f, ok := byFile[p.FileID]
		if !ok {
			out = append(out, PackUpdate{PackID: p.ID, FileID: p.FileID, Kind: UpdateFileRemoved})
			continue
		}
		if fileChanged(p, f) {
			out = append(out, PackUpdate{PackID: p.ID, FileID: p.FileID, Kind: UpdateFileChanged, Size: f.Size})
		}
	}

	for _, f := range remote {
		if !seen[f.FileID] {
			out = append(out, PackUpdate{FileID: f.FileID, Kind: UpdateFileAdded, Size: f.Size})
		}
	}
	return out
}

func fileChanged(p Pack, f SubmissionFile) bool {
	if p.SourceMD5 != "" && f.MD5Checksum != "" {
		return !strings.EqualFold(p.SourceMD5, f.MD5Checksum)
	}
	if p.SourceAddedAt == 0 {
		return false // no baseline recorded (installed before this feature)
	}
	// fallback to date if source didnt provide md5
	return f.AddedAt > p.SourceAddedAt
}
