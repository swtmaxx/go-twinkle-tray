//go:build windows

package winapi

import (
	"log"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"go-twinkle-tray/internal/config"
)

var (
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey = user32.NewProc("UnregisterHotKey")
)

const (
	wmHotKey = 0x0312
	modAlt   = 0x0001
	modCtrl  = 0x0002
	modShift = 0x0004
	modWin   = 0x0008
	modNoRep = 0x4000
)

type llHotkeyEntry struct {
	combo   parsedCombo
	binding config.HotkeyBinding
}

var (
	llHotkeyMu      sync.Mutex
	llHotkeyActive  *winHotkeyManager
	llHotkeyCBOnce  sync.Once
	llHotkeyCB      uintptr
)

func getLLHotkeyCallback() uintptr {
	llHotkeyCBOnce.Do(func() {
		llHotkeyCB = syscall.NewCallback(llHotkeyHookProc)
	})
	return llHotkeyCB
}

type winHotkeyManager struct {
	lifecycleMu sync.Mutex
	mu          sync.Mutex
	threadID    uint32
	done        chan struct{}
	llEntries   []llHotkeyEntry
	onTrigger   func(action, target, arg string)
	lastFire    map[int]time.Time
}

func NewHotkeyManager() HotkeyManager {
	return &winHotkeyManager{}
}

func (m *winHotkeyManager) Reload(enabled bool, bindings []config.HotkeyBinding, onTrigger func(action, target, arg string)) {
	m.lifecycleMu.Lock()
	defer m.lifecycleMu.Unlock()
	m.stopLocked()
	if !enabled || len(bindings) == 0 {
		return
	}

	done := make(chan struct{})
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)

		var msg winMsg
		// Initialize thread message queue before advertising threadID.
		_, _, _ = procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)

		tid, _, _ := procGetCurrentThreadId.Call()
		m.mu.Lock()
		m.threadID = uint32(tid)
		m.done = done
		m.mu.Unlock()

		registered := make(map[int]config.HotkeyBinding)
		var llEntries []llHotkeyEntry
		for i, b := range bindings {
			c, ok := parseCombo(b.Combo)
			if !ok {
				log.Printf("hotkey parse failed: %q", b.Combo)
				continue
			}
			// CapsLock (0x14) is frequently intercepted by Windows/IME under RegisterHotKey;
			// handle it directly via WH_KEYBOARD_LL fallback along with any failed RegisterHotKey.
			useLL := c.vk == 0x14 || strings.Contains(strings.ToLower(b.Combo), "caps")
			if !useLL {
				var mods uint32 = modNoRep
				if c.alt {
					mods |= modAlt
				}
				if c.ctrl {
					mods |= modCtrl
				}
				if c.shift {
					mods |= modShift
				}
				if c.win {
					mods |= modWin
				}
				id := i + 1
				r, _, err := procRegisterHotKey.Call(0, uintptr(id), uintptr(mods), uintptr(c.vk))
				if r != 0 {
					registered[id] = b
					continue
				}
				log.Printf("RegisterHotKey failed for %q (vk=0x%X mods=0x%X): %v; using LL hook fallback", b.Combo, c.vk, mods, err)
			}
			llEntries = append(llEntries, llHotkeyEntry{combo: c, binding: b})
		}

		var hKbd uintptr
		if len(llEntries) > 0 {
			m.mu.Lock()
			m.llEntries = llEntries
			m.onTrigger = onTrigger
			m.lastFire = map[int]time.Time{}
			m.mu.Unlock()

			llHotkeyMu.Lock()
			llHotkeyActive = m
			llHotkeyMu.Unlock()

			hKbd, _, _ = procSetWindowsHookExW.Call(whKeyboardLL, getLLHotkeyCallback(), 0, 0)
		}
		close(ready)

		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			if msg.Message == wmHotKey {
				id := int(msg.WParam)
				if b, ok := registered[id]; ok && onTrigger != nil {
					go onTrigger(b.Action, b.Target, b.Arg)
				}
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}

		if hKbd != 0 {
			_, _, _ = procUnhookWindowsHookEx.Call(hKbd)
		}
		llHotkeyMu.Lock()
		if llHotkeyActive == m {
			llHotkeyActive = nil
		}
		llHotkeyMu.Unlock()
		m.mu.Lock()
		m.llEntries = nil
		m.onTrigger = nil
		m.mu.Unlock()

		for id := range registered {
			_, _, _ = procUnregisterHotKey.Call(0, uintptr(id))
		}
	}()
	<-ready
}

func llHotkeyHookProc(code int32, wParam, lParam uintptr) uintptr {
	if code == hcAction && lParam != 0 {
		msg := uint32(wParam)
		if msg == wmKeyDown || msg == wmSysKeyDown {
			kbd := *(*kbdLLHookStruct)(*(*unsafe.Pointer)(unsafe.Pointer(&lParam)))
			llHotkeyMu.Lock()
			m := llHotkeyActive
			llHotkeyMu.Unlock()
			if m != nil {
				ctrl := isVkDown(vkControl)
				alt := isVkDown(vkMenu)
				shift := isVkDown(vkShift)
				win := isVkDown(vkLWin) || isVkDown(vkRWin)
				now := time.Now()
				var toFire []config.HotkeyBinding
				var swallow bool

				m.mu.Lock()
				for idx, e := range m.llEntries {
					c := e.combo
					if c.vk == kbd.VkCode && c.ctrl == ctrl && c.alt == alt && c.shift == shift && c.win == win {
						if prev, ok := m.lastFire[idx]; !ok || now.Sub(prev) > 250*time.Millisecond {
							m.lastFire[idx] = now
							toFire = append(toFire, e.binding)
						}
						swallow = true
					}
				}
				cb := m.onTrigger
				m.mu.Unlock()

				if cb != nil {
					for _, b := range toFire {
						go cb(b.Action, b.Target, b.Arg)
					}
				}
				if swallow {
					return 1
				}
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
}

func (m *winHotkeyManager) Stop() {
	m.lifecycleMu.Lock()
	defer m.lifecycleMu.Unlock()
	m.stopLocked()
}

func (m *winHotkeyManager) stopLocked() {
	m.mu.Lock()
	tid := m.threadID
	done := m.done
	m.threadID = 0
	m.done = nil
	m.mu.Unlock()
	if tid != 0 {
		_, _, _ = procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
		if done != nil {
			select {
			case <-done:
			case <-time.After(time.Second):
			}
		}
	}
}
