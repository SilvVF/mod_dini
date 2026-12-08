package main

import (
	"changeme/mod3d"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	singleflight "golang.org/x/sync/singleflight"

	"github.com/wailsapp/wails/v3/pkg/application"
	bolt "go.etcd.io/bbolt"
)

var ErrPackNotCold = errors.New("pack is not cold")
var ErrModBusy = errors.New("this mod is being installed or changed")

type ModService struct {
	app             *application.App
	hk              *Hotkeys
	providers       ProviderRegistry
	ks              *KeybindStore
	fs              *FolderStore
	db              *bolt.DB
	sweeper         *Sweeper
	settings        *SettingsStore
	modLocks        sync.Map
	pw              *ProcessWatcher
	checkingUpdates atomic.Bool
	updateFlight    singleflight.Group
}

func NewModService(app *application.App, db *bolt.DB, hk *Hotkeys) *ModService {
	settingsStore, err := NewSettingsStore(db)
	if err != nil {
		panic(err)
	}

	ms := &ModService{
		settings: settingsStore,
		app:      app,
		hk:       hk,
		db:       db,
		fs:       &FolderStore{db: db},
		providers: ProviderRegistry{
			"gamebanana": NewGameBanana(&GbApi{}),
			"huihui":     &HuiHuiProvider{},
		},
		pw: NewProcessWatcher(time.Second * 2),
	}

	ms.ks = &KeybindStore{
		db: ms.db,
		ms: ms,
	}

	return ms
}

func (ms *ModService) OpenModFolder(modId string) error {

	mod, err := ms.getMod(modId)
	if err != nil {
		return err
	}

	toolDir, err := ms.toolRoot(mod.ToolId)
	if err != nil {
		return err
	}

	modDir := filepath.Join(toolDir, mod.Submission.Provider, mod.Submission.SubmissionID)
	info, err := os.Stat(modDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		modDir = filepath.Dir(modDir)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", filepath.Clean(modDir))
	case "darwin":
		cmd = exec.Command("open", modDir)
	default:
		cmd = exec.Command("xdg-open", modDir)
	}

	log.Println(cmd.Args)

	return cmd.Run()
}

func (ms *ModService) lockMod(modID string) (unlock func()) {
	v, _ := ms.modLocks.LoadOrStore(modID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (ms *ModService) tryLockMod(modID string) (unlock func(), ok bool) {
	v, _ := ms.modLocks.LoadOrStore(modID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	if !mu.TryLock() {
		return nil, false
	}
	return mu.Unlock, true
}

func (ms *ModService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	ms.sweeper = NewSweeper(ms, ctx)

	if err := ms.settings.Sync(ms.DefaultSettings()); err != nil {
		panic(err)
	}

	if err := ms.db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(DL_BUCKET)
		return err
	}); err != nil {
		panic(err)
	}

	if err := ms.seedTools(); err != nil {
		panic(err)
	}

	// todo(should be fast enough to call blocking possibly move to goroutine + event when finished if startup is slow)
	if err := ms.reconcile(); err != nil {
		log.Printf("reconcile: %v", err)
	}

	changes := ms.settings.Changes()
	go func() {
		for c := range changes {
			log.Printf("changed setting: %v", c)
			ms.app.Event.Emit("setting-updated", c)
		}
	}()

	go ms.sweeper.Run()
	processEvents := ms.pw.Watch(ctx, "GenshinImpact.exe", "StarRail.exe", "ZenlessZoneZero.exe", "Client-Win64-Shipping.exe")

	go func() {
		for {
			event, ok := <-processEvents
			if !ok {
				break
			}
			ms.app.Event.Emit("process-event", event)
		}
	}()

	return nil
}

func (ms *ModService) RunningProcesses() map[string]ProcessEvent {
	return ms.pw.Current("GenshinImpact.exe", "StarRail.exe", "ZenlessZoneZero.exe", "Client-Win64-Shipping.exe")
}

type PackPreview struct {
	Payload *mod3d.ViewerPayload `json:"payload"`
	Mod     ModSaved             `json:"mod"`
	Pack    Pack                 `json:"pack"`
}

func (ms *ModService) PreviewPack(modID, packID string) (PackPreview, error) {

	ms.sweeper.CancelAndWait(modID)

	unlock := ms.lockMod(modID)
	defer unlock()

	mod, err := ms.getMod(modID)
	if err != nil {
		return PackPreview{}, err
	}

	pack, _, ok := mod.GetPackage(packID)
	if !ok {
		return PackPreview{}, errors.New("pack does not exist")
	}
	if !slices.Contains([]StorageState{StorageWarm, StorageActive}, pack.Storage) {
		return PackPreview{}, errors.New("pack was not in warm or active")
	}

	paths, err := ms.packPaths(mod, pack)
	if err != nil {
		return PackPreview{}, err
	}

	baseModelMods := ms.getBaseModelMods(mod)

	log.Println(baseModelMods)

	payload, err := mod3d.ParseMod(
		expectedPath(paths, pack.Storage),
		nil,
		baseModelMods,
		mod3d.QualityHigh,
	)

	if payload == nil {
		return PackPreview{
			Payload: payload,
			Mod:     mod,
			Pack:    pack,
		}, errors.New("no payload for preview")
	}

	return PackPreview{
		Payload: payload,
		Mod:     mod,
		Pack:    pack,
	}, err
}

func (ms *ModService) StartGame(tool ToolID) error {
	exeSubPath := "Resources\\Bin\\XXMI Launcher.exe"
	dir, err := GetSetting[string](ms.settings, "xxmi.folder")
	if err != nil {
		return err
	}

	exeFilePath := filepath.Join(dir, exeSubPath)
	cmd := exec.Command(
		exeFilePath,
		"--nogui",
		"--xxmi",
		tool,
	)

	return cmd.Run()
}

func (ms *ModService) getBaseModelMods(mod ModSaved) []mod3d.BaseModelMod {
	result := []mod3d.BaseModelMod{}

	mods, err := ms.Initial()
	if err != nil {
		log.Println("base model mods:", err)
		return result
	}

	for _, m := range mods {
		if !isRelatedMod(mod, m) {
			continue
		}
		for _, p := range m.Packs {
			paths, err := ms.packPaths(m, p)
			if err != nil {
				continue
			}
			result = append(result, mod3d.BaseModelMod{
				Provider: m.Submission.Provider,
				ModID:    m.ID,
				FileID:   p.FileID,
				Name:     p.Name,
				Path:     expectedPath(paths, p.Storage),
			})
		}
	}

	return result
}

func isRelatedMod(mod, other ModSaved) bool {
	if other.ID == mod.ID {
		return false
	}
	sameCharacter := other.CharacterId != "" && other.CharacterId == mod.CharacterId
	sameCategory := other.Submission.Category != "" && other.Submission.Category == mod.Submission.Category
	return sameCharacter || sameCategory
}

func (ms *ModService) OpenWindow(path string) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	u := url.URL{
		Path: "/",
	}

	q := u.Query()
	q.Set("route", path)
	u.RawQuery = q.Encode()

	window := ms.app.Window.NewWithOptions(
		application.WebviewWindowOptions{
			Title:            "Dini",
			URL:              u.String(),
			BackgroundColour: application.NewRGB(6, 7, 15),
			Width:            1280,
			Height:           800,
		},
	)

	ms.hk.AddWindow(window, false)
}

func (ms *ModService) OpenKeybindsWindow(toolId ToolID) {

	u := url.URL{Path: "/"}
	q := u.Query()
	q.Set("route", fmt.Sprintf("/keybinds/%s", toolId))
	u.RawQuery = q.Encode()

	window := ms.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "keybinds-window",
		Width:            460,
		Height:           680,
		DisableResize:    true,
		BackgroundColour: application.NewRGB(6, 7, 15),
		AlwaysOnTop:      true,
		URL:              u.String(),
	})
	ms.hk.AddWindow(window, false)
}

func (ms *ModService) UpdateKey(update ModKeybindUpdate) error {
	return ms.ks.UpdateKey(update)
}

func (ms *ModService) CurrentBindsForTool(toolId ToolID) ([]ModKeyBindPreset, error) {

	modMap, err := ms.Initial()
	if err != nil {
		return nil, err
	}

	mods := slices.Collect(maps.Values(modMap))

	binds := make([]ModKeyBindPreset, len(mods))
	for i, m := range mods {
		preset, _ := ms.ks.getCurrentKeybinds(m)
		binds[i] = preset
	}

	return binds, nil
}

func (ms *ModService) GetCurrentBinds(modId string) (ModKeyBindPreset, error) {
	return ms.ks.GetCurrent(modId)
}

func (ms *ModService) GetKeybindPreset(modId string) (map[string]ModKeyBindPreset, error) {
	return ms.ks.GetForMod(modId)
}

func (ms *ModService) GetKeyBindsPresets() (map[string]map[string]ModKeyBindPreset, error) {
	return ms.ks.GetAll()
}

func (ms *ModService) Initial() (map[string]ModSaved, error) {

	res := map[string]ModSaved{}

	err := ms.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(DL_BUCKET)
		if b == nil {
			return ErrDownloadBucketNotCreated
		}
		return b.ForEach(func(k, v []byte) error {
			var mod ModSaved
			err := json.Unmarshal(v, &mod)
			if err != nil {
				return err
			}

			res[string(k)] = mod

			return nil
		})
	})

	return res, err
}

func (ms *ModService) toolRoot(toolID ToolID) (string, error) {
	root, err := GetSetting[string](ms.settings, toolFolderKey(toolID))
	if err != nil {
		return "", err
	}
	if root == "" {
		return "", fmt.Errorf("the %s folder is not set", toolID)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return "", fmt.Errorf("the %s folder %q is not available", toolID, root)
	}
	return root, nil
}

func (ms *ModService) getMod(id string) (ModSaved, error) {
	var mod ModSaved
	err := ms.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(DL_BUCKET)
		data := bucket.Get([]byte(id))

		return json.Unmarshal(data, &mod)
	})
	return mod, err
}

type ModInfoUpdate struct {
	Name        *string
	CharacterId *string
}

func (ms *ModService) UpdateInfo(modId string, update ModInfoUpdate) error {
	_, err := ms.updateMod(modId, func(mod *ModSaved) error {
		if update.Name != nil {
			mod.Submission.Name = *update.Name
		}
		if update.CharacterId != nil {
			mod.CharacterId = *update.CharacterId
			mod.CharacterSource = "user"
		}

		return nil
	})

	return err
}

func (ms *ModService) EnablePacks(modID string, ids []string) error {
	ms.sweeper.CancelAndWait(modID)

	unlock := ms.lockMod(modID)
	defer unlock()

	mod, err := ms.getMod(modID)
	if err != nil {
		return err
	}

	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}

	var errs []error
	for _, p := range mod.Packs {
		var err error
		switch {
		case want[p.ID] && p.Storage == StorageActive:
			// nothing to do
		case want[p.ID]:
			err = ms.activate(mod, p) // Warm: rename. Cold: Restoring, extract to temp, rename, Active, delete archive
		case p.Storage == StorageActive:
			err = ms.deactivate(mod, p) // rename, then state=Warm with DisabledAt=now
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("pack %s: %w", p.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (ms *ModService) CompressMod(modId string) error {
	err := ms.EnablePacks(modId, []string{})
	if err != nil {
		return err
	}

	return ms.sweeper.forceSingle(modId)
}

func (ms *ModService) deactivate(mod ModSaved, p Pack) error {
	if p.Storage != StorageActive {
		return fmt.Errorf("cannot deactivate pack %s in storage state %d", p.ID, p.Storage)
	}

	paths, err := ms.packPaths(mod, p)
	if err != nil {
		return err
	}

	if _, err := os.Stat(paths.disabled); err == nil {
		return fmt.Errorf("%s already exists", paths.disabled)
	}

	if err := os.Rename(paths.active, paths.disabled); err != nil {
		return fmt.Errorf("disable %s (is the game or tool using it?): %w", p.ID, err)
	}

	if _, err := ms.updatePack(mod.ID, p.ID, func(cur *Pack) error {
		cur.Storage = StorageWarm
		cur.DisabledAt = time.Now().Unix()
		return nil
	}); err != nil {
		if rerr := os.Rename(paths.disabled, paths.active); rerr != nil {
			log.Printf("deactivate: rollback rename failed for %s: %v", p.ID, rerr)
		}
		return err
	}

	return nil
}

func (ms *ModService) activate(mod ModSaved, p Pack) error {
	paths, err := ms.packPaths(mod, p)
	if err != nil {
		return err
	}

	switch p.Storage {
	case StorageWarm:
		if err := os.Rename(paths.disabled, paths.active); err != nil {
			return err
		}
	case StorageCold:
		if err := ms.restore(mod, p, paths); err != nil {
			return err
		}
	default:
		return fmt.Errorf("cannot activate pack %s in storage state %d", p.ID, p.Storage)
	}

	hash, size, err := dirMD5(paths.active)
	if err != nil {
		return err
	}

	if _, err := ms.updatePack(mod.ID, p.ID, func(cur *Pack) error {
		cur.Storage = StorageActive
		cur.DisabledAt = 0
		cur.ArchiveFormat = ""
		cur.ArchiveSize = 0
		cur.Manifest.Hash = hash
		cur.Manifest.Size = size
		return nil
	}); err != nil {
		return err
	}

	if p.Storage == StorageCold {
		if err := os.Remove(paths.archive); err != nil {
			log.Printf("activate: could not remove archive %s: %v", paths.archive, err)
		}
	}
	return nil
}

// restore extracts a cold pack into a temp folder and renames it into place.
// On any failure the archive is untouched and the pack goes back to Cold.
func (ms *ModService) restore(mod ModSaved, p Pack, paths packPaths) (err error) {
	if _, err := ms.updatePack(mod.ID, p.ID, func(cur *Pack) error {
		if cur.Storage != StorageCold {
			return ErrPackNotCold
		}
		cur.Storage = StorageRestoring
		return nil
	}); err != nil {
		return err
	}

	defer func() {
		os.RemoveAll(paths.temp)
		if err != nil {
			ms.setStorage(mod.ID, p.ID, StorageCold)
		}
	}()

	if err = os.RemoveAll(paths.temp); err != nil { // leftover from a crash
		return err
	}
	if err = ms.extractArchive(mod.ID, p.ID, paths.archive, paths.temp); err != nil {
		return err
	}

	return os.Rename(paths.temp, paths.active)
}

func (ms *ModService) extractArchive(modID, packID, archivePath, dst string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	return ArchiveExtract(ExtractOptions{
		ctx:       context.Background(),
		archive:   f,
		dst:       dst,
		overwrite: true,
		onProgress: func(progress, total int64) {
			ms.app.Event.Emit("mod-download-progress", DataProgress{
				ID:        modID,
				PackageID: packID,
				Kind:      "storage",
				State:     int(StorageRestoring),
				Total:     total,
				Progress:  progress,
			})
		},
	})
}

func (ms *ModService) setStorage(modID, packID string, state StorageState) {
	if _, err := ms.updatePack(modID, packID, func(cur *Pack) error {
		cur.Storage = state
		return nil
	}); err != nil {
		log.Printf("set storage %d for pack %s: %v", state, packID, err)
	}
}

type packPaths struct {
	active   string // <root>/<dir>/<name>                the tool loads this
	disabled string // <root>/<dir>/DISABLED_<name>        warm form
	temp     string // <root>/<dir>/DISABLED_<name>.tmp    extraction target, ignored by the tool
	archive  string // <root>/<dir>/<name><ArchiveFormat>   cold form
	part     string
}

func (ms *ModService) packPaths(mod ModSaved, p Pack) (packPaths, error) {
	root, err := ms.toolRoot(mod.ToolId)
	if err != nil {
		return packPaths{}, err
	}

	dir := filepath.Join(root, filepath.Dir(p.Manifest.RelPath))
	base := filepath.Base(p.Manifest.RelPath)

	return packPaths{
		active:   filepath.Join(dir, base),
		disabled: filepath.Join(dir, "DISABLED_"+base),
		temp:     filepath.Join(dir, "DISABLED_"+base+".tmp"),
		archive:  filepath.Join(dir, base+p.ArchiveFormat),
		part:     filepath.Join(dir, base+".part"),
	}, nil
}

func expectedPath(paths packPaths, state StorageState) string {
	switch state {
	case StorageActive:
		return paths.active
	case StorageCold:
		return paths.archive
	case StorageCompressing:
		return paths.temp
	case StorageNone:
		return ""
	case StorageRestoring:
		return ""
	case StorageWarm:
		return paths.disabled
	default:
		panic(fmt.Sprintf("unexpected main.StorageState: %#v", state))
	}
}

func (ms *ModService) Remove(modId string, deleteMeta bool) error {

	ms.sweeper.CancelAndWait(modId)

	// idk how i want to handle this for now just drop until
	// mod is not busy feels better than stalling until whatever action completes.
	unlock, ok := ms.tryLockMod(modId)
	if !ok {
		return ErrModBusy
	}
	defer unlock()

	mod, err := ms.getMod(modId)
	if err != nil {
		return err
	}

	toolDir, err := ms.toolRoot(mod.ToolId)
	if err != nil {
		return err
	}

	err = ms.db.Update(func(tx *bolt.Tx) error {
		modDir := filepath.Join(toolDir, mod.Submission.Provider, mod.Submission.SubmissionID)
		if err := os.RemoveAll(modDir); err != nil {
			return err
		}

		err = tx.Bucket(DL_BUCKET).Delete([]byte(mod.ID))
		if err != nil {
			return err
		}

		if deleteMeta {
			keybinds := tx.Bucket(KEYBIND_BUCKET)
			if keybinds != nil {
				keybinds.DeleteBucket([]byte(mod.ID))
			}

			cleanModUpdates(tx, mod.ID)
		}

		return nil
	})

	if err != nil {
		return err
	}

	ms.app.Event.Emit("mod-removed", modId)

	return nil
}

func (ms *ModService) Save(toolId ToolID, sub Submission, files []SubmissionFile, selected []Pack) error {
	if _, ok := toolByID(toolId); !ok {
		return fmt.Errorf("unknown tool %q", toolId)
	}

	outputDir, err := ms.toolRoot(toolId)
	if err != nil {
		return err
	}

	modID := sub.Provider + ":" + sub.SubmissionID
	log.Printf("save mod=%s tool=%s packs=%d", modID, toolId, len(selected))

	ms.sweeper.CancelAndWait(modID)

	// need to do this because files on disk are edited and rely on previous state for same mod.
	unlock, ok := ms.tryLockMod(modID)
	if !ok {
		return ErrModBusy
	}
	defer unlock()

	modDir := filepath.Join(outputDir, sub.Provider, sub.SubmissionID)
	if err := os.RemoveAll(modDir); err != nil {
		return err
	}

	mod := ModSaved{
		ID:              modID,
		ToolId:          toolId,
		Submission:      sub,
		SubmissionFiles: files,
		Packs:           []Pack{},
	}

	for _, s := range selected {
		mod.Packs = append(mod.Packs, Pack{
			ID:      s.ID,
			ModID:   modID,
			FileID:  s.FileID,
			Name:    s.Name,
			State:   InstallQueued,
			Storage: StorageNone,
		})
	}

	meta, ok := ms.resolveModMeta(&mod.ToolId, sub.Provider, sub.Category)
	if !ok && sub.Hero != nil && *sub.Hero != "" {
		meta, ok = ms.resolveModMeta(&mod.ToolId, "local", *sub.Hero)
	}

	if ok {
		mod.ToolId = meta.ToolID
		mod.CharacterId = meta.CharacterID
		mod.CharacterSource = "category"
		mod.Submission.Hero = &meta.CharacterID
	}

	log.Printf("[mod] saving mod=%s subProvider=%s subCat=%s subHero=%v packs=%d metaOk=%v meta=%v", mod.ID, sub.Provider, sub.Category, sub.Hero, len(mod.Packs), ok, meta)

	data, err := json.Marshal(mod)
	if err != nil {
		return err
	}

	err = ms.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(DL_BUCKET).Put([]byte(modID), data)
	})
	if err != nil {
		return err
	}

	ms.app.Event.Emit("mod-update", mod)

	return ms.downloadMod(ms.app.Context(), mod)
}

type ModMeta struct {
	ToolID      string
	CharacterID string
}

func (ms *ModService) resolveModMeta(toolId *string, providerID, category string) (ModMeta, bool) {
	if category == "" {
		return ModMeta{}, false
	}

	rootFolders, err := ms.FolderConfig()
	if err != nil {
		log.Printf("resolveModMeta: %v", err)
		return ModMeta{}, false
	}

	// A specific tool was requested: only search that root.
	if toolId != nil && *toolId != "" {
		root, ok := rootFolders[*toolId]
		if !ok {
			log.Printf("resolveModMeta: root folder does not exist for toolId=%s", *toolId)
			return ModMeta{}, false
		}
		return findCharacterInRoot(*toolId, root, providerID, category)
	}

	// No tool specified: search every root.
	for id, root := range rootFolders {
		if meta, ok := findCharacterInRoot(id, root, providerID, category); ok {
			return meta, true
		}
	}

	return ModMeta{}, false
}

func findCharacterInRoot(toolId string, root RootFolder, providerID, category string) (ModMeta, bool) {
	for fid, folder := range root.Characters.Characters {
		if folder.Sources[providerID] == category || folder.Sources["local"] == category {
			return ModMeta{
				ToolID:      toolId,
				CharacterID: fid,
			}, true
		}
	}
	return ModMeta{}, false
}
func (ms *ModService) Page(providerId, pageId string) (SubmissionPage, error) {
	prov, err := ms.providers.Get(providerId)
	if err != nil {
		return SubmissionPage{}, err
	}

	p, err := prov.Page(context.Background(), pageId)
	if err != nil {
		return p, err
	}

	if meta, ok := ms.resolveModMeta(nil, providerId, p.Submission.Category); ok {
		p.ResolvedToolId = &meta.ToolID
		p.Submission.Hero = &meta.CharacterID
	}

	// TODO(update the submission for the mod)
	// sets the updates for the mod based on new page
	if mod, err := ms.getMod(p.Submission.Provider + ":" + p.Submission.SubmissionID); err == nil {
		ms.applyPage(mod, p)
	}

	log.Println("resolved", p.Submission.Hero, p.ResolvedToolId)

	return p, nil
}

func (ms *ModService) Subcategories(provider string, category string) (ProviderSubcategoryList, error) {
	prov, err := ms.providers.Get(provider)
	if err != nil {
		return ProviderSubcategoryList{}, err
	}

	return prov.Subcategories(context.Background(), category)
}

func (ms *ModService) List(p ListParams) (SubmissionList, error) {
	log.Println("list params", p)

	prov, err := ms.providers.Get(p.Provider)
	if err != nil {
		return SubmissionList{}, err
	}

	return prov.List(context.Background(), p)
}
