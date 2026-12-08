// hotkeys.go
package main

import (
	"log"
	"slices"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"golang.design/x/hotkey"
)

type binding struct {
	name  string
	combo string // display only, e.g. "Ctrl+Shift+M"
	desc  string // display only
	mods  []hotkey.Modifier
	key   hotkey.Key
	// run returns true if Go fully handled the press.
	// A nil run, or a false return, forwards the press to one window.
	run func(window *application.WebviewWindow) bool
}

type BindingInfo struct {
	Name  string `json:"name"`
	Combo string `json:"combo"`
	Desc  string `json:"desc"`
}

type HotkeyEvent struct {
	WindowId   uint   `json:"windowId"`
	WindowName string `json:"windowName"`
	Event      string `json:"event"`
}

type Hotkeys struct {
	ms   *ModService
	app  *application.App
	hks  []*hotkey.Hotkey
	stop chan struct{}

	mu      sync.Mutex
	main    *application.WebviewWindow
	windows []*application.WebviewWindow
	focused *application.WebviewWindow
}

type KeybindsService struct {
	h *Hotkeys
}

func (s *KeybindsService) List() []BindingInfo {
	var out []BindingInfo
	for _, b := range s.h.bindings() {
		out = append(out, BindingInfo{b.name, b.combo, b.desc})
	}
	return out
}

func NewHotkeys() *Hotkeys {
	return &Hotkeys{
		stop: make(chan struct{}),
	}
}

func (h *Hotkeys) attach(app *application.App, ms *ModService) {
	h.app, h.ms = app, ms
}

// registers a window for hotkey targeting.
func (h *Hotkeys) AddWindow(w *application.WebviewWindow, isMain bool) {
	h.mu.Lock()
	h.windows = append(h.windows, w)
	if isMain {
		h.main = w
	}
	if h.focused == nil {
		h.focused = w
	}
	h.mu.Unlock()

	w.RegisterHook(events.Common.WindowFocus, func(*application.WindowEvent) {
		h.mu.Lock()
		h.focused = w
		h.mu.Unlock()
	})

	w.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.windows = slices.DeleteFunc(h.windows, func(x *application.WebviewWindow) bool { return x.ID() == w.ID() })
		if h.focused == w {
			h.focused = nil
		}
		if h.main == w {
			h.main = nil
		}
	})
}

// target picks the single window that receives a forwarded hotkey:
// the last focused window if it's visible, otherwise the main window,
// otherwise any remaining window.
func (h *Hotkeys) target() *application.WebviewWindow {
	if h.focused != nil && h.focused.IsVisible() {
		return h.focused
	}
	if h.main != nil {
		return h.main
	}
	if len(h.windows) > 0 {
		return h.windows[0]
	}
	return nil
}

// All hotkey definitions live here.
func (h *Hotkeys) bindings() []binding {
	return []binding{
		{
			name:  "toggle-keysheet",
			desc:  "toggle the keysheet visible",
			combo: "Ctrl + Shift + M",
			mods:  []hotkey.Modifier{hotkey.ModCtrl, hotkey.ModShift},
			key:   hotkey.KeyM,
			run: func(w *application.WebviewWindow) bool {
				if w != nil && w.Name() == "keybinds-window" {
					w.Close()
					return true
				}
				// event sent to frontend to open correct tool window
				return false
			},
		},
		{
			name:  "quit",
			desc:  "quit the app",
			combo: "Ctrl + Shift + Q",
			mods:  []hotkey.Modifier{hotkey.ModCtrl, hotkey.ModShift},
			key:   hotkey.KeyQ,
			run: func(w *application.WebviewWindow) bool {
				h.app.Quit()
				return true
			},
		},
	}
}

func (h *Hotkeys) dispatch(b binding) {
	log.Println("running", b.name)

	h.mu.Lock()
	defer h.mu.Unlock()

	target := h.target()
	if b.run != nil && b.run(target) {
		return
	}
	if target != nil {
		target.EmitEvent("hotkey", HotkeyEvent{
			WindowId:   target.ID(),
			WindowName: target.Name(),
			Event:      b.name,
		})
	}
}

func (h *Hotkeys) Start() {
	for _, b := range h.bindings() {
		hk := hotkey.New(b.mods, b.key)
		if err := hk.Register(); err != nil {
			log.Printf("hotkey %s: %v", b.name, err)
			continue
		}
		h.hks = append(h.hks, hk)

		go func(b binding) {
			for {
				select {
				case <-hk.Keydown():
					h.dispatch(b)
				case <-h.stop:
					return
				}
			}
		}(b)
	}
}

func (h *Hotkeys) Stop() {
	close(h.stop)
	for _, hk := range h.hks {
		hk.Unregister()
	}
}
